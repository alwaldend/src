package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-yaml"
)

// TestGuestConfig checks that the launch arguments follow a nondefault profile.
func TestGuestConfig(t *testing.T) {
	const profile = `cpus: 3
memoryMiB: 3072
diskGiB: 21
acceleration: kvm
gpu: virtio-gpu-pci
network:
  isolated: false
  dhcpStart: 10.0.2.31
  talosHostPort: 50123
  kubeHostPort: 16443
`
	cfg, err := parseConfig([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(cfg.args("firmware.fd", 7443), " ")
	for _, want := range []string{
		"-accel kvm", "-cpu host", "-smp 3", "-m 3072", "-device virtio-gpu-pci",
		"-nic user,model=virtio-net-pci,dhcpstart=10.0.2.31,restrict=off,",
		"hostfwd=tcp:127.0.0.1:50123-10.0.2.31:50000", "hostfwd=tcp:127.0.0.1:16443-10.0.2.31:7443",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("missing %q in %v", want, args)
		}
	}
	*cfg.Network.Isolated = true
	isolated := strings.Join(cfg.args("firmware.fd", 7443), " ")
	if !strings.Contains(isolated, "restrict=on") || strings.Contains(isolated, "hostfwd") {
		t.Errorf("isolated launch opened a network: %s", isolated)
	}
	for from, to := range map[string]string{
		"50123":             "0",
		"16443":             "50123",
		"isolated: false":   "isolated: null",
		"false":             "not-a-boolean",
		"21":                "-1",
		"  isolated: false": "",
		"cpus: 3":           "cpus: 0",
		"memoryMiB: 3072":   "memoryMiB: -1",
		"diskGiB: 21":       "diskGiB: 0",
		"kvm":               "invalid",
		"virtio-gpu-pci":    "bad,option",
		"10.0.2.31":         "invalid",
		"dhcpStart":         "dhcpStrat",
	} {
		if _, err := parseConfig([]byte(strings.Replace(profile, from, to, 1))); err == nil {
			t.Errorf("accepted replacing %q with %q", from, to)
		}
	}
}

// TestDeployWithoutGuest rejects a missing session before looking for a cluster.
func TestDeployWithoutGuest(t *testing.T) {
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", t.TempDir())
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "unrelated"))
	cmd := newCommand()
	cmd.SetArgs([]string{"deploy"})
	cmd.SetErr(io.Discard)
	if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), "no active desktop") {
		t.Fatalf("expected a missing desktop session, got %v", err)
	}
}

// TestSessionOwnership protects a running guest from a competing launcher.
func TestSessionOwnership(t *testing.T) {
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", t.TempDir())
	first, err := newSession(false)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(first.dir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatal("expected a private session directory")
	}
	if _, err := newSession(false); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second launch did not preserve the active guest: %v", err)
	}
	if err := os.RemoveAll(first.root); err != nil {
		t.Fatal(err)
	}
	next, err := newSession(false)
	if err != nil {
		t.Fatal(err)
	}
	if next.dir == first.dir {
		t.Fatal("replacement guest reused the previous credential path")
	}
}

// TestCancelledLaunch checks that failed seed creation cannot leave a partial guest.
func TestCancelledLaunch(t *testing.T) {
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	cmd := newCommand()
	cmd.SetArgs([]string{flag.Arg(0), "--isolated"})
	cmd.SetErr(io.Discard)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := cmd.ExecuteContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a cancelled launch, got %v", err)
	}
	if entries, err := os.ReadDir(scratch); err != nil || len(entries) != 0 {
		t.Fatalf("cancelled launch left %v (error %v)", entries, err)
	}
}

// TestRejectConfigArgs checks that callers cannot supply Talos settings to QEMU.
func TestRejectConfigArgs(t *testing.T) {
	cmd := newCommand()
	cmd.SetArgs([]string{flag.Arg(0), "tool", "metadata", "network", "patch"})
	cmd.SetErr(io.Discard)
	if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), "accepts 1 arg") {
		t.Fatalf("expected an argument count error, got %v", err)
	}
}

// seedHostname reads only the expected hostname from the merged machine configuration.
func seedHostname(t *testing.T, scratch string) string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(scratch, "talos-qemu-*", "seed", "user-data"))
	if err != nil || len(paths) != 1 {
		t.Fatal("expected one private seed")
	}
	file, err := os.Open(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	for {
		var doc struct {
			// Kind discriminates Talos configuration documents.
			Kind string `yaml:"kind"`
			// Hostname is the effective hostname after all patches.
			Hostname string `yaml:"hostname"`
		}
		if err := decoder.Decode(&doc); err != nil {
			t.Fatal("missing or unreadable hostname in private seed")
		}
		if doc.Kind == "HostnameConfig" && doc.Hostname != "" {
			return doc.Hostname
		}
	}
}

// TestBoot observes the real guest and exits through QEMU's serial multiplexer.
func TestBoot(t *testing.T) {
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	log, err := os.Create(filepath.Join(os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"), "console.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()

	input, keys, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer keys.Close()
	output, console := io.Pipe()
	defer output.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	cmd := newCommand()
	cmd.SetArgs(append(flag.Args(), "--headless", "--isolated"))
	cmd.SetIn(input)
	cmd.SetOut(console)
	done := make(chan error, 1)
	go func() {
		done <- cmd.ExecuteContext(ctx)
		console.Close()
	}()

	var graphics, configured, hostname, seed, healthy bool
	var wantHostname string
	lines := bufio.NewScanner(output)
	for lines.Scan() {
		line := lines.Text()
		switch {
		case strings.Contains(line, "Initialized virtio_gpu"):
			graphics = true
		case strings.Contains(line, "entering maintenance service"):
			cancel()
			t.Error("Talos entered maintenance mode")
		case strings.Contains(line, "found config disk (cidata) at /dev/vdb"):
			seed = true
		case strings.Contains(line, "machine config loaded successfully"):
			wantHostname = fmt.Sprintf(`"hostname": %q`, seedHostname(t, scratch))
			configured = strings.Contains(line, `"sources": ["nocloud"]`)
			if !configured {
				t.Error("expected NoCloud as the only configuration source")
				cancel()
			}
		case configured && strings.Contains(line, "setting hostname") && strings.Contains(line, wantHostname):
			hostname = true
		case strings.Contains(line, "service[apid](Running): Health check successful"):
			healthy = true
		default:
			continue
		}
		if _, err := log.WriteString(line + "\n"); err != nil {
			t.Fatal(err)
		}
		if graphics && configured && healthy {
			if _, err := keys.WriteString("\x01x"); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, output); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !graphics || !configured || !healthy || !hostname || !seed {
		t.Fatalf("graphics=%t configured=%t healthy=%t hostname=%t seedOnVdb=%t, see console.log", graphics, configured, healthy, hostname, seed)
	}
	if entries, err := os.ReadDir(scratch); err != nil || len(entries) != 0 {
		t.Fatalf("guest cleanup left %v (error %v)", entries, err)
	}
}
