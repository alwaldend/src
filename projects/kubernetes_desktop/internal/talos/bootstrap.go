package talos

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// Bootstrap initializes a fresh guest through its loopback Talos forward
// and writes a private kubeconfig. The launcher supplies the startup deadline.
func Bootstrap(ctx context.Context, session string, guest netip.Addr, hostPort uint16) error {
	files, err := runfiles.New()
	if err != nil {
		return fmt.Errorf("locate bootstrap tools: %w", err)
	}
	client, err := files.Rlocation(talosctlRunfile)
	if err != nil {
		return fmt.Errorf("resolve talosctl: %w", err)
	}
	run := func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, client, args...)
		cmd.Env = append(os.Environ(), files.Env()...)
		cmd.Stderr = io.Discard
		data, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("talosctl %s: %w", args[0], err)
		}
		return data, nil
	}
	if err := bootstrap(ctx, session, guest, hostPort, run); err != nil {
		return fmt.Errorf("initialize Talos guest: %w", err)
	}
	return nil
}

// bootstrap retries only reads. A lost bootstrap reply may already have created etcd.
func bootstrap(ctx context.Context, session string, guest netip.Addr, hostPort uint16, run func(context.Context, ...string) ([]byte, error)) error {
	flags := []string{
		"--talosconfig", filepath.Join(session, "talosconfig"),
		"--endpoints", fmt.Sprintf("127.0.0.1:%d", hostPort),
		"--nodes", guest.String(),
	}
	read := func(ready func([]byte) bool, args ...string) ([]byte, error) {
		args = append(args, flags...)
		for {
			attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
			data, err := run(attempt, args...)
			cancel()
			if err == nil && (ready == nil || ready(data)) {
				return data, nil
			}
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("wait for talosctl %s: %w", args[0], ctx.Err())
			case <-time.After(time.Second):
			}
		}
	}
	// The API answers before etcd's dependencies are ready. The fresh
	// control plane waits in Preparing to join a peer or receive bootstrap.
	preparing := regexp.MustCompile(`(?m)^STATE[ \t]+Preparing[ \t]*$`)
	if _, err := read(preparing.Match, "service", "etcd"); err != nil {
		return fmt.Errorf("wait for etcd to prepare: %w", err)
	}
	if _, err := run(ctx, append([]string{"bootstrap"}, flags...)...); err != nil {
		return fmt.Errorf("bootstrap etcd: %w", err)
	}
	data, err := read(nil, "kubeconfig", "--merge=false", "-")
	if err != nil {
		return fmt.Errorf("retrieve guest kubeconfig: %w", err)
	}
	if len(data) == 0 {
		return errors.New("talosctl returned an empty kubeconfig")
	}
	if err := os.WriteFile(filepath.Join(session, "kubeconfig"), data, 0o600); err != nil {
		return fmt.Errorf("write guest kubeconfig: %w", err)
	}
	return nil
}
