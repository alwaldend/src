package main

import (
	"bufio"
	"context"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// TestConnected exercises the launch, deploy and kubectl targets without sharing a developer's session.
func TestConnected(t *testing.T) {
	root := t.TempDir()
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", root)
	t.Setenv("HOME", root)
	ctx, cancel := context.WithTimeout(t.Context(), 22*time.Minute)
	defer cancel()
	launcher, err := runfiles.Rlocation(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	deployer, err := runfiles.Rlocation(flag.Arg(1))
	if err != nil {
		t.Fatal(err)
	}
	client, err := runfiles.Rlocation(flag.Arg(3))
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{flag.Arg(2), "--headless", "--no-apps"}, flag.Args()[4:]...)
	cmd := exec.CommandContext(ctx, launcher, args...)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 15 * time.Second
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	messages, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var applied, reapplied, desktop bool
	var failure string
	lines := bufio.NewScanner(messages)
	for lines.Scan() {
		line := lines.Text()
		if strings.HasPrefix(line, "Isolated Talos boot.") {
			t.Error("connected_test requires network.isolated: false and no --isolated flag")
			cancel()
		}
		// Keep the launcher's error without dumping guest or client logs.
		if strings.HasPrefix(line, "Error: ") {
			failure = line
		}
		if strings.HasPrefix(line, "namespace/") {
			applied = true
		}
		if strings.HasPrefix(line, "deployment.apps/") {
			desktop = true
		}
		if strings.HasPrefix(line, "Desktop cluster ready.") {
			// A failed check must still let the parent shut down QEMU.
			reapplied = t.Run("reapply-and-launch", func(t *testing.T) {
				checkDesktop(t, ctx, client, deployer)
			})
			if _, err := io.WriteString(input, "\x01x"); err != nil {
				t.Error("could not stop guest")
				cancel()
			}
		}
	}
	if err := lines.Err(); err != nil {
		t.Error(err)
		cancel()
	}
	err = cmd.Wait()
	if t.Failed() {
		return // The failure that triggered cancellation is already reported.
	}
	if err != nil {
		t.Fatalf("connected launcher failed: %v, %s", err, failure)
	}
	if !applied || !desktop || !reapplied {
		t.Fatalf("namespace=%t desktop=%t reapply=%t", applied, desktop, reapplied)
	}
	if _, err := os.Stat(filepath.Join(root, "out", "kubernetes-desktop")); !os.IsNotExist(err) {
		t.Fatal("desktop session survived guest shutdown")
	}
	evidence := filepath.Join(os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"), "deployment.log")
	const milestones = "GNOME applied by digest\nempty catalog populated without replacing GNOME\nSettings installed\n" +
		"Firefox launched on demand by digest\nWayland socket available to UID 1000 without a service account token\n" +
		"Rapid activations created one browser pod\nImmediate Firefox relaunch reopened the same profile database\nsession removed\n"
	if err := os.WriteFile(evidence, []byte(milestones), 0o600); err != nil {
		t.Fatal(err)
	}
}

// checkDesktop adds Firefox to an empty catalog and activates a real GNOME launcher.
func checkDesktop(t *testing.T, ctx context.Context, client, deployer string) {
	kubectl := func(args ...string) string {
		t.Helper()
		data, err := exec.CommandContext(ctx, client, append([]string{"kubectl"}, args...)...).Output()
		if err != nil {
			if args[0] == "wait" {
				t.Fatalf("guest kubectl wait %s: %v", args[1], err)
			}
			t.Fatalf("guest kubectl %s: %v", args[0], err)
		}
		return strings.TrimSpace(string(data))
	}
	desktop := func() string {
		return kubectl("get", "pods", "-l", "app.kubernetes.io/name=gnome",
			`-o=jsonpath={.items[*].metadata.namespace} {.items[*].metadata.name} {.items[*].metadata.uid} {.items[*].spec.containers[0].image}`)
	}
	before := desktop()
	gnome := strings.Fields(before)
	if len(gnome) != 4 || !strings.Contains(gnome[3], "@sha256:") {
		t.Fatal("expected a single GNOME pod pinned by digest")
	}
	if kubectl("get", "podtemplates", "-o=name") != "" {
		t.Fatal("expected an empty catalog before the first deploy")
	}
	result, err := exec.CommandContext(ctx, deployer, "deploy").Output()
	if err != nil || !strings.Contains(string(result), "deployment.apps/") {
		t.Fatalf("reapply desktop: %v", err)
	}
	if desktop() != before {
		t.Fatal("unchanged redeployment replaced the desktop session")
	}

	if kubectl("get", "podtemplates", "firefox", "-o=name") != "podtemplate/firefox" {
		t.Fatal("expected the Firefox template in the desktop namespace")
	}
	const browser = "app.kubernetes.io/name=firefox"
	if kubectl("get", "pods", "-l", browser, "-o=name") != "" {
		t.Fatal("Firefox started before activation")
	}
	// Package maintainer scripts do not run during OCI layer extraction.
	// Check the resulting login, service and render setup in the guest.
	kubectl("exec", gnome[1], "-c", "gnome", "--", "sh", "-ec", `
		test "$(id -u desktop)" = 1000
		test "$(getent passwd desktop | cut -d: -f6)" = /home/desktop
		for group in $(id -nG desktop); do
		    case "$group" in desktop|video|render|audio) ;; *) exit 1 ;; esac
		done
		test -x /usr/lib/systemd/systemd-logind
		test /etc/systemd/system/display-manager.service -ef /usr/lib/systemd/system/gdm.service
		test -s /usr/share/wayland-sessions/gnome.desktop
		test -s /usr/lib/x86_64-linux-gnu/dri/swrast_dri.so`)
	launch := func(previous string) []string {
		t.Helper()
		kubectl("exec", gnome[1], "-c", "gnome", "--", "runuser", "-u", "desktop", "--",
			"env", "XDG_RUNTIME_DIR=/run/user/1000", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus",
			"WAYLAND_DISPLAY=/run/desktop-wayland/wayland-0", "timeout", "60", "sh", "-ec", `
			test -x /usr/bin/gnome-control-center
			entry=/usr/local/share/applications/firefox.desktop
			until test -s "$entry"; do sleep 1; done
			gio launch "$entry" &
			gio launch "$entry"
			wait`)
		if previous != "" {
			kubectl("wait", "--for=delete", "pod/"+previous, "--timeout=60s")
		}
		kubectl("wait", "--for=create", "pods", "-l", browser, "--timeout=60s")
		state := kubectl("wait", "--for=condition=Ready", "pods", "-l", browser, "--timeout=2m",
			`-o=jsonpath={.metadata.name} {.metadata.ownerReferences[0].name} {.spec.containers[*].image} {.spec.automountServiceAccountToken} {.spec.containers[*].securityContext.privileged}`)
		firefox := strings.Fields(state)
		unprivileged := len(firefox) == 4 || len(firefox) == 5 && firefox[4] == "false"
		if !unprivileged || !strings.Contains(firefox[2], "@sha256:") || firefox[3] != "false" {
			t.Fatal("expected one unprivileged Firefox pod pinned by digest with token mounting disabled")
		}
		return firefox
	}
	// The main Firefox process must open the existing history database.
	// A mounted profile alone does not prove that the browser uses it.
	openDatabase := func(pod string) string {
		t.Helper()
		return kubectl("exec", pod, "-c", "firefox", "--", "timeout", "60", "sh", "-ec", `
			while true; do
				for fd in /proc/1/fd/*; do
					if [ "$fd" -ef /profile/places.sqlite ]; then
						exec stat -c %d:%i /profile/places.sqlite
					fi
				done
				sleep 1
			done`)
	}
	firefox := launch("")
	database := openDatabase(firefox[0])
	kubectl("exec", firefox[0], "-c", "firefox", "--", "sh", "-ec", `
		test "$(id -u)" = 1000
		test "$(id -G)" = 1000
		test "$(stat -c %u:%a "$XDG_RUNTIME_DIR")" = 1000:700
		test "$(stat -c %u /run)" = 0
		test -s "$SSL_CERT_FILE"
		test "$(stat -c %u:%a /profile)" = 1000:700
		test -S "$WAYLAND_DISPLAY"
		test ! -e /var/run/secrets/kubernetes.io/serviceaccount/token
		touch /profile/.profile-test`)
	// Signal the browser itself and click again before waiting for Job cleanup.
	kubectl("exec", firefox[0], "-c", "firefox", "--", "sh", "-ec", "kill -TERM 1")
	next := launch(firefox[0])
	if next[0] == firefox[0] {
		t.Fatal("expected a replacement browser pod")
	}
	if database == "" || openDatabase(next[0]) != database {
		t.Fatal("replacement Firefox did not reopen the same database")
	}
	kubectl("exec", next[0], "-c", "firefox", "--", "sh", "-ec",
		`test -f /profile/.profile-test && test -s /profile/places.sqlite`)
}
