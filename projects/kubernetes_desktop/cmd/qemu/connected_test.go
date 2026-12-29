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

// TestConnected exercises both launchers without sharing a developer's session.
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
	args := append([]string{flag.Arg(2), "--headless"}, flag.Args()[4:]...)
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
			before := desktopIdentity(t, ctx, client, root)
			result, err := exec.CommandContext(ctx, deployer, "deploy").Output()
			reapplied = err == nil && strings.Contains(string(result), "deployment.apps/")
			if reapplied && desktopIdentity(t, ctx, client, root) != before {
				t.Error("unchanged redeployment replaced the desktop session")
			}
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
	if err := os.WriteFile(evidence, []byte("GNOME applied by digest\nunchanged pod after reapply\nsession removed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// desktopIdentity checks that the single running desktop uses a pinned image.
func desktopIdentity(t *testing.T, ctx context.Context, client, root string) string {
	t.Helper()
	sessions, err := filepath.Glob(filepath.Join(root, "out", "kubernetes-desktop", "guest-*"))
	if err != nil || len(sessions) != 1 {
		t.Error("expected one active guest")
		return ""
	}
	dir := sessions[0]
	port, err := os.ReadFile(filepath.Join(dir, "kube-port"))
	if err != nil {
		t.Error(err)
		return ""
	}
	data, err := exec.CommandContext(ctx, client,
		"--kubeconfig="+filepath.Join(dir, "kubeconfig"), "--server=https://127.0.0.1:"+string(port),
		"get", "pods", "--all-namespaces", "-l", "app.kubernetes.io/name=gnome",
		`-o=jsonpath={.items[*].metadata.uid} {.items[*].spec.containers[0].image}`).Output()
	fields := strings.Fields(string(data))
	if err != nil || len(fields) != 2 || !strings.Contains(fields[1], "@sha256:") {
		t.Errorf("expected a single GNOME pod pinned by digest, query error %v", err)
		return ""
	}
	return fields[0]
}
