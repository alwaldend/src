package deploy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// kubectlRunfile locates the pinned client.
var kubectlRunfile string

// manifestsRunfile locates the staged development Kustomization.
var manifestsRunfile string

// manifestRoot resolves the entry file so Kustomize can load siblings even
// when Bazel's test sandbox represents each runfile as a separate symlink.
func manifestRoot() (string, error) {
	dir, err := runfiles.Rlocation(manifestsRunfile)
	if err != nil {
		return "", fmt.Errorf("locate development manifests: %w", err)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(dir, "kustomization.yaml"))
	if err != nil {
		return "", fmt.Errorf("resolve development Kustomization: %w", err)
	}
	return filepath.Dir(path), nil
}

// Apply waits for the guest's single node and applies the dev Kustomization.
// The caller supplies the launch deadline and owns the private session.
func Apply(ctx context.Context, session string, hostPort uint16, out io.Writer) error {
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("deploy requires a deadline")
	}
	if !filepath.IsAbs(session) || hostPort == 0 {
		return errors.New("deploy requires an absolute session directory and a forwarded port")
	}
	config := filepath.Join(session, "kubeconfig")
	info, err := os.Lstat(config)
	if err != nil {
		return fmt.Errorf("locate guest kubeconfig: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 || info.Size() == 0 {
		return errors.New("expected a private, nonempty guest kubeconfig")
	}
	client, err := runfiles.Rlocation(kubectlRunfile)
	if err != nil {
		return fmt.Errorf("locate kubectl: %w", err)
	}
	env, err := runfiles.Env()
	if err != nil {
		return fmt.Errorf("locate kubectl runfiles: %w", err)
	}
	dir, err := manifestRoot()
	if err != nil {
		return fmt.Errorf("prepare deployment: %w", err)
	}
	server := fmt.Sprintf("https://127.0.0.1:%d", hostPort)
	flags := []string{"--kubeconfig=" + config, "--server=" + server, "--cache-dir=" + filepath.Join(session, "cache")}
	run := func(stdout io.Writer, args ...string) error {
		current, err := os.Lstat(config)
		if err != nil {
			return fmt.Errorf("locate active guest kubeconfig: %w", err)
		}
		if !os.SameFile(info, current) {
			return errors.New("desktop session changed")
		}
		cmd := exec.CommandContext(ctx, client, append(flags, args...)...)
		cmd.Env = append(env, "HOME="+session, "PATH="+os.Getenv("PATH"))
		cmd.Stdout = stdout
		// Kubectl diagnostics may contain credential or manifest contents.
		cmd.Stderr = io.Discard
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("run kubectl: %w", errors.Join(err, ctx.Err()))
		}
		return nil
	}
	for {
		var ready bytes.Buffer
		err := run(&ready, "get", "nodes", "--request-timeout=10s", `-o=jsonpath={.items[*].status.conditions[?(@.type=="Ready")].status}`)
		if err == nil && ready.String() == "True" {
			break
		}
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return fmt.Errorf("query guest nodes: %w", err)
		}
		select {
		case <-ctx.Done():
			if err != nil {
				return fmt.Errorf("wait for Kubernetes API at %s: %w", server, errors.Join(err, ctx.Err()))
			}
			return fmt.Errorf("wait for a Ready guest node: %w", ctx.Err())
		case <-time.After(2 * time.Second):
		}
	}
	if err := run(out, "apply", "-k", dir, "-o", "name"); err != nil {
		return fmt.Errorf("apply kustomize/dev to %s: %w", server, err)
	}
	return nil
}
