package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstalledPayload verifies that the copied executable can start on its own.
func TestInstalledPayload(t *testing.T) {
	if os.Getenv("INSTALL_BINARY_PAYLOAD") == "1" {
		t.Log("installed executable started")
	}
}

// TestCacheDestination keeps cached tools independent of shell commands.
func TestCacheDestination(t *testing.T) {
	installer := filepath.Join(os.Getenv("TEST_SRCDIR"), os.Getenv("TEST_WORKSPACE"),
		"tools/file_installer/cmd/install_binary/install_binary_/install_binary")
	home := t.TempDir()
	t.Setenv("HOME", home)
	source := filepath.Join(home, "source")
	cache := filepath.Join(home, ".cache", "alwaldend", "tools", "al")
	shell := filepath.Join(home, ".local", "bin", "al")
	override := filepath.Join(home, "custom directory")
	write := func(content string, flags ...string) {
		t.Helper()
		if err := os.WriteFile(source, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"--source", source, "--name", "al"}, flags...)
		if output, err := exec.CommandContext(t.Context(), installer, args...).CombinedOutput(); err != nil {
			t.Fatalf("install: %v: %s", err, output)
		}
	}
	write("shell")
	write("cached", "--cache")
	stamp := filepath.Join(filepath.Dir(cache), ".al.repair")
	if _, err := os.Lstat(stamp); !os.IsNotExist(err) {
		t.Fatalf("ordinary installation produced repair metadata: %v", err)
	}
	var previous string
	for range 2 {
		if err := os.Chmod(cache, 0o111); err != nil {
			t.Fatal(err)
		}
		_, readErr := os.ReadFile(cache)
		write("refreshed", "--cache")
		if readErr == nil {
			// A privileged account can read the original without a repair stamp.
			break
		}
		content, err := os.ReadFile(stamp)
		if err != nil || len(content) == 0 || string(content) == previous {
			t.Fatalf("cache repair did not invalidate the previous lookup: %v", err)
		}
		previous = string(content)
	}
	write("custom", "--cache", "--directory", override)
	for path, want := range map[string]string{
		shell: "shell", cache: "refreshed", filepath.Join(override, "al"): "custom",
	} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s: got %q, %v, want %q", path, got, err, want)
		}
	}
}

// TestInaccessibleCacheEntry covers a readable mode behind an access restriction.
func TestInaccessibleCacheEntry(t *testing.T) {
	installer := filepath.Join(os.Getenv("TEST_SRCDIR"), os.Getenv("TEST_WORKSPACE"),
		"tools/file_installer/cmd/install_binary/install_binary_/install_binary")
	directory := t.TempDir()
	private := t.TempDir()
	target := filepath.Join(private, "target")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(directory, "tool")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(private, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(private, 0o700); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.Stat(target); err == nil {
		t.Skip("cannot restrict access for this account")
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), installer, "--cache", "--directory", directory,
		"--source", installer, "--name", "tool")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("install: %v: %s", err, output)
	}
	if _, err := os.Stat(filepath.Join(directory, ".tool.repair")); err != nil {
		t.Fatalf("inaccessible entry replaced without a repair stamp: %v", err)
	}
}

// TestInstallMany checks source and name pairing before any cache writes.
func TestInstallMany(t *testing.T) {
	installer := filepath.Join(os.Getenv("TEST_SRCDIR"), os.Getenv("TEST_WORKSPACE"),
		"tools/file_installer/cmd/install_binary/install_binary_/install_binary")
	directory := t.TempDir()
	args := []string{"--cache", "--directory", directory}
	for _, name := range []string{"first", "second"} {
		source := filepath.Join(directory, name+".source")
		if err := os.WriteFile(source, []byte(name), 0o755); err != nil {
			t.Fatal(err)
		}
		args = append(args, "--source", source, "--name", name)
	}
	if err := exec.CommandContext(t.Context(), installer, args[:len(args)-2]...).Run(); err == nil {
		t.Fatal("accepted a source without a matching name")
	}
	if _, err := os.Stat(filepath.Join(directory, "first")); !os.IsNotExist(err) {
		t.Fatalf("malformed request changed the cache: %v", err)
	}
	if output, err := exec.CommandContext(t.Context(), installer, args...).CombinedOutput(); err != nil {
		t.Fatalf("install: %v: %s", err, output)
	}
	for _, name := range []string{"first", "second"} {
		if content, err := os.ReadFile(filepath.Join(directory, name)); err != nil || string(content) != name {
			t.Errorf("wrong payload for %s: %q, %v", name, content, err)
		}
	}
}

// TestInstallBinary exercises the built installer and the resulting executable.
func TestInstallBinary(t *testing.T) {
	installer := filepath.Join(os.Getenv("TEST_SRCDIR"), os.Getenv("TEST_WORKSPACE"),
		"tools/file_installer/cmd/install_binary/install_binary_/install_binary")
	source, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "with spaces", "bin")
	arguments := []string{"--source", source, "--name", "fixture", "--directory", directory}
	for range 2 {
		if output, err := exec.CommandContext(t.Context(), installer, arguments...).CombinedOutput(); err != nil {
			t.Fatalf("install: %v: %s", err, output)
		}
	}
	installed := filepath.Join(directory, "fixture")
	content, err := os.ReadFile(installed)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(content) != sha256.Sum256(expected) {
		t.Fatal("installed bytes differ from source")
	}
	info, err := os.Stat(installed)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("installed permissions: %v", info.Mode().Perm())
	}
	command := exec.CommandContext(t.Context(), installed, "-test.run=^TestInstalledPayload$", "-test.v")
	command.Env = append(os.Environ(), "INSTALL_BINARY_PAYLOAD=1")
	if output, err := command.CombinedOutput(); err != nil || !strings.Contains(string(output), "installed executable started") {
		t.Fatalf("run installed executable: %v: %s", err, output)
	}
	for _, invalid := range [][]string{
		{"--source", source + ".missing", "--name", "fixture", "--directory", directory},
		{"--source", source, "--name", "../escape", "--directory", directory},
		{"--source", directory, "--name", "fixture", "--directory", directory},
	} {
		if output, err := exec.CommandContext(t.Context(), installer, invalid...).CombinedOutput(); err == nil {
			t.Fatalf("invalid install succeeded: %s", output)
		}
	}
	after, err := os.ReadFile(installed)
	if err != nil || sha256.Sum256(after) != sha256.Sum256(expected) {
		t.Fatalf("failed update changed prior installation: %v", err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary installation residue: %v: %v", entries, err)
	}
	digest := sha256.Sum256(content)
	receipt, err := json.MarshalIndent(map[string]any{
		"sha256": hex.EncodeToString(digest[:]), "mode": "0755",
		"executed": true, "replaced": true, "failed_update_preserved": true,
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if output := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); output != "" {
		if err := os.WriteFile(filepath.Join(output, "installation.json"), receipt, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
