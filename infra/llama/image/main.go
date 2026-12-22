package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// asset describes a companion file selected by the rental profile.
type asset struct {
	// URL identifies the pinned Hugging Face download.
	URL string `json:"url"`
	// Path is the server's local filename.
	Path string `json:"path"`
	// SHA256 authenticates both cached and newly downloaded files.
	SHA256 string `json:"sha256"`
}

// main forwards server arguments unchanged and preserves child exit codes.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() > 0 {
			os.Exit(exit.ExitCode())
		}
		os.Exit(1)
	}
}

// run prepares the profile before exposing the service.
func run(ctx context.Context, args []string) error {
	const dynamic = "/etc/traefik/dynamic"
	syscall.Umask(0o077)
	if err := os.MkdirAll(dynamic, 0o700); err != nil {
		return fmt.Errorf("prepare proxy: %w", err)
	}
	if raw := os.Getenv("LLAMA_ASSETS"); raw != "" {
		var assets []asset
		if err := json.Unmarshal([]byte(raw), &assets); err != nil {
			return fmt.Errorf("decode LLAMA_ASSETS: %w", err)
		}
		for _, a := range assets {
			if err := a.install(ctx, "/workspace"); err != nil {
				return fmt.Errorf("prepare companion: %w", err)
			}
		}
	}
	services, cancel := context.WithCancel(ctx)
	defer cancel()
	server := child(services, "llama-server", args...)
	proxy := child(services, "traefik", "--entrypoints.https.address=:7860", "--entrypoints.https.transport.respondingtimeouts.readtimeout=0",
		"--providers.file.directory="+dynamic, "--providers.file.watch=true", "--global.checknewversion=false", "--global.sendanonymoususage=false")
	if err := supervise(cancel, server, proxy); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("shutdown: %w", ctx.Err())
		}
		return fmt.Errorf("service: %w", err)
	}
	return nil
}

// child gives each process a bounded graceful shutdown.
func child(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// supervise stops and reaps the peer even if the second process fails to start.
func supervise(cancel context.CancelFunc, server, proxy *exec.Cmd) error {
	if err := server.Start(); err != nil {
		return fmt.Errorf("start server: %w", err)
	}
	if err := proxy.Start(); err != nil {
		cancel()
		_ = server.Wait()
		return fmt.Errorf("start proxy: %w", err)
	}
	done := make(chan error, 2)
	go func() { done <- server.Wait() }()
	go func() { done <- proxy.Wait() }()
	first := <-done
	cancel()
	<-done
	if first != nil {
		return fmt.Errorf("process exited: %w", first)
	}
	return nil
}

// install stages downloads on the destination filesystem for atomic replacement.
func (a asset) install(ctx context.Context, dir string) error {
	digest, err := hex.DecodeString(a.SHA256)
	if err != nil || len(digest) != sha256.Size || !strings.HasPrefix(a.URL, "https://huggingface.co/") || filepath.Dir(a.Path) != dir || !strings.HasSuffix(a.Path, ".gguf") {
		return errors.New("invalid companion source, path or digest")
	}
	if a.matches(a.Path) {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("prepare workspace: %w", err)
	}
	tmp, err := os.MkdirTemp(dir, ".download-*")
	if err != nil {
		return fmt.Errorf("stage companion: %w", err)
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "asset.gguf")
	download, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	if err := child(download, "llama", "download", "-mu", a.URL, "-m", file).Run(); err != nil {
		return fmt.Errorf("download companion: %w", err)
	}
	if !a.matches(file) {
		return errors.New("companion SHA-256 verification failed")
	}
	if err := os.Rename(file, a.Path); err != nil {
		return fmt.Errorf("install companion: %w", err)
	}
	return nil
}

// matches treats missing and unreadable files as unverified.
func (a asset) matches(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return err == nil && hex.EncodeToString(h.Sum(nil)) == a.SHA256
}
