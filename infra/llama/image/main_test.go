package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestInstall checks that an invalid download cannot replace a cached file.
func TestInstall(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	a := asset{URL: "https://huggingface.co/example/model", Path: filepath.Join(dir, "model.gguf"), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("good")))}
	if err := os.WriteFile(a.Path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"bad", "good", "unused"} {
		script := "#!/bin/sh\nprintf " + value + " > \"$5\"\n"
		if err := os.WriteFile(filepath.Join(dir, "llama"), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		err := a.install(t.Context(), dir)
		if (err != nil) != (value == "bad") {
			t.Fatalf("download %s: %v", value, err)
		}
		want := "good"
		if value == "bad" {
			want = "old"
		}
		if got, err := os.ReadFile(a.Path); err != nil || string(got) != want {
			t.Fatalf("cached %q: %v", got, err)
		}
	}
}

// TestSupervise checks peer shutdown and preservation of the first failure.
func TestSupervise(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	peer := child(ctx, "/bin/sleep", "30")
	failed := child(ctx, "/bin/sh", "-c", "exit 17")
	err := supervise(cancel, peer, failed)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 17 || peer.ProcessState == nil || peer.ProcessState.Success() {
		t.Fatalf("exit %v, peer %v", err, peer.ProcessState)
	}
}

// TestBoot verifies the account environment is authoritative even for old payloads.
func TestBoot(t *testing.T) {
	key := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, k := range []string{key, key + "\n", "", "invalid", key + "\n" + key, "command=\"false\" " + key} {
		t.Setenv("SSH_PUBLIC_KEY", k)
		raw, err := json.Marshal(map[string]any{"key": key[:len(key)-1] + "B", "args": []string{"--name", "a b"}, "assets": []asset{{Path: "/workspace/file"}}})
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := decodeBoot(base64.StdEncoding.EncodeToString(raw))
		if k != key && k != key+"\n" {
			if err == nil {
				t.Fatal("accepted invalid public key")
			}
			continue
		}
		if err != nil || cfg.authorizedKey != key+"\n" || len(cfg.Args) != 2 || cfg.Args[1] != "a b" || len(cfg.Assets) != 1 || cfg.Assets[0].Path != "/workspace/file" {
			t.Fatalf("boot = %+v, error %v", cfg, err)
		}
	}
}
