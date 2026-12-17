package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestFailedBuild rejects missing artifacts and partial output from failed commands.
func TestFailedBuild(t *testing.T) {
	for _, tc := range []struct {
		name   string
		script string
	}{
		{"missing", "exit 0"},
		{"failed", "echo partial > \"$OUT_DIR/image\"; exit 42"},
		{"link", "/bin/ln -s /etc/hosts \"$OUT_DIR/image\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			entry := filepath.Join(root, "build/soong/soong_ui.bash")
			if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(entry, []byte("#!/bin/bash\n"+tc.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(root, "result")
			err := build(t.Context(), configuration{Root: root, Output: dest, Artifacts: []string{"image"}}, "", io.Discard)
			if err == nil {
				t.Fatal("accepted invalid build")
			}
			var exit *exec.ExitError
			if tc.name == "failed" && (!errors.As(err, &exit) || exit.ExitCode() != 42) {
				t.Fatalf("lost exit status: %v", err)
			}
			if tc.name == "missing" && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected error: %v", err)
			}
			if _, err := os.Lstat(filepath.Join(dest, "image")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected exported image: %v", err)
			}
		})
	}
}

// TestRepoCheckout models a sandbox that contains only the symlinked lock.
func TestRepoCheckout(t *testing.T) {
	repo, sandbox := t.TempDir(), t.TempDir()
	lock := filepath.Join(repo, "checkout.lock")
	if err := os.WriteFile(lock, []byte("<manifest/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(sandbox, "checkout.lock")
	if err := os.Symlink(lock, manifest); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(repo, "checkout/build/soong/soong_ui.bash")
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".", filepath.Join(repo, "checkout/loop")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte("#!/bin/bash\n[[ -L loop ]] && echo ok > \"$OUT_DIR/image\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := configuration{CheckoutLock: manifest, Output: sandbox, Artifacts: []string{"image"}}
	if err := build(t.Context(), cfg, "", io.Discard); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(sandbox, "image")); err != nil || string(got) != "ok\n" {
		t.Fatalf("image %q: %v", got, err)
	}
}
