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
	cfg.Acceleration = "tcg"
	*cfg.Network.Isolated = true
	isolated := strings.Join(cfg.args("firmware.fd", 7443), " ")
	if !strings.Contains(isolated, "-accel tcg -cpu max") {
		t.Errorf("software profile did not select the emulated CPU: %s", isolated)
	}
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

// TestCommandsWithoutGuest rejects both commands before looking for a cluster.
func TestCommandsWithoutGuest(t *testing.T) {
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", t.TempDir())
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "unrelated"))
	for _, args := range [][]string{{"deploy"}, {"kubectl", "get", "pods", "-o=name"}} {
		cmd := newCommand()
		cmd.SetArgs(args)
		cmd.SetErr(io.Discard)
		if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), "no active desktop") {
			t.Errorf("%s without a guest: %v", args[0], err)
		}
	}
}

// testGuest reserves an active session with a private, offline kubeconfig.
func testGuest(t *testing.T) session {
	t.Helper()
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", t.TempDir())
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "unrelated"))
	guest, err := newSession(false)
	if err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string]string{
		"kube-port":  "23456",
		"kubeconfig": "apiVersion: v1\nkind: Config\ncurrent-context: desktop-test\n",
	} {
		if err := os.WriteFile(filepath.Join(guest.dir, file), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return guest
}

// TestGuestKubectl exercises the pinned client offline with a private test session.
func TestGuestKubectl(t *testing.T) {
	testGuest(t)
	run := func(args ...string) (string, error) {
		cmd := newCommand()
		cmd.SetArgs(append([]string{"kubectl"}, args...))
		var output strings.Builder
		cmd.SetOut(&output)
		cmd.SetErr(io.Discard)
		if err := cmd.ExecuteContext(t.Context()); err != nil {
			return "", fmt.Errorf("run guest client: %w", err)
		}
		return strings.TrimSpace(output.String()), nil
	}
	if got, err := run("config", "view", "-o=jsonpath={.current-context}"); err != nil || got != "desktop-test" {
		t.Fatalf("read test guest context: %q, %v", got, err)
	}
	for _, flag := range []string{"--kubeconfig=/dev/null", "--server=https://example.invalid", "-shttps://example.invalid"} {
		if _, err := run("config", "view", flag); err == nil {
			t.Errorf("accepted a guest connection override %q", flag)
		}
	}
}

// TestSessionImages models rebuilding the cache before a failed deployment.
// The old digest must still work even on the first pull after that failure.
func TestSessionImages(t *testing.T) {
	guest, build := testGuest(t), t.TempDir()
	rebuild := func(version string) {
		t.Helper()
		for _, path := range []string{
			"blob/sha256-" + version,
			"manifests/test.invalid/browser/digest/sha256-" + version,
			"manifests/test.invalid/browser/reference/dev",
		} {
			file := filepath.Join(build, path)
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(version), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	rebuild("old")
	cache, err := stageImages(guest.dir, build)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(build); err != nil {
		t.Fatal(err)
	}
	rebuild("new")
	// A missing overlay stops the apply before it can contact any cluster.
	oldCache, oldManifests := imageCacheRunfile, manifestsRunfile
	t.Cleanup(func() { imageCacheRunfile, manifestsRunfile = oldCache, oldManifests })
	imageCacheRunfile, manifestsRunfile = build, t.TempDir()
	cmd := newCommand()
	cmd.SetArgs([]string{"deploy"})
	cmd.SetErr(io.Discard)
	if err := cmd.ExecuteContext(t.Context()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a missing overlay: %v", err)
	}
	if err := os.RemoveAll(build); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"blob/sha256-old": "old",
		"blob/sha256-new": "new",
		"manifests/test.invalid/browser/digest/sha256-old": "old",
		"manifests/test.invalid/browser/digest/sha256-new": "new",
		"manifests/test.invalid/browser/reference/dev":     "new",
	} {
		got, err := os.ReadFile(filepath.Join(cache, path))
		if err != nil || string(got) != want {
			t.Errorf("%s: got %q (%v), want %q", path, got, err, want)
		}
	}
}

// TestBootOverlay models rebuilding :deploy while Kubernetes bootstraps.
func TestBootOverlay(t *testing.T) {
	guest, build := t.TempDir(), t.TempDir()
	cache := filepath.Join(guest, "images")
	digest := filepath.Join(cache, "manifests", "test.invalid", "browser", "digest")
	if err := os.MkdirAll(digest, 0o700); err != nil {
		t.Fatal(err)
	}
	blobs := filepath.Join(cache, "blob")
	if err := os.Mkdir(blobs, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sha256-config", "sha256-layer"} {
		if err := os.WriteFile(filepath.Join(blobs, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const manifest = `{"config":{"digest":"sha256:config"},"layers":[{"digest":"sha256:layer"}]}`
	if err := os.WriteFile(filepath.Join(digest, "sha256-old"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	// Bazel's test sandbox exposes each input as a symlink.
	inputs := t.TempDir()
	for _, name := range []string{"kustomization.yaml", "app.yaml"} {
		if err := os.Symlink(filepath.Join(inputs, name), filepath.Join(build, name)); err != nil {
			t.Fatal(err)
		}
	}
	const pins = "images:\n- name: test.invalid/browser\n  digest: sha256:"
	writeOverlay := func(version string) {
		t.Helper()
		for file, data := range map[string]string{"kustomization.yaml": pins + version, "app.yaml": version} {
			if err := os.WriteFile(filepath.Join(build, file), []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	writeOverlay("old")
	dir, err := snapshotOverlay(cache, build)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	writeOverlay("new")
	for file, want := range map[string]string{"kustomization.yaml": pins + "old", "app.yaml": "old"} {
		if got, err := os.ReadFile(filepath.Join(dir, file)); err != nil || string(got) != want {
			t.Errorf("%s changed during bootstrap: got %q (%v)", file, got, err)
		}
	}
	if _, err := snapshotOverlay(cache, build); err == nil {
		t.Error("accepted a pin that the session mirror cannot serve")
	}
	if err := os.Remove(filepath.Join(blobs, "sha256-layer")); err != nil {
		t.Fatal(err)
	}
	if err := verifyPins(dir, cache); err == nil {
		t.Error("accepted a manifest whose layer disappeared during staging")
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
