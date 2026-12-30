package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"git.alwaldend.com/alwaldend/src/projects/kubernetes_desktop/internal/deploy"
	"git.alwaldend.com/alwaldend/src/projects/kubernetes_desktop/internal/talos"
	"github.com/spf13/cobra"
)

// sessionDir scopes the connected guest to the checkout that launched it.
func sessionDir() (string, error) {
	root := os.Getenv("BUILD_WORKSPACE_DIRECTORY")
	if !filepath.IsAbs(root) {
		return "", errors.New("use bazel run to identify the desktop workspace")
	}
	return filepath.Join(root, "out", "kubernetes-desktop"), nil
}

// session owns a private root until shutdown. Each guest gets a unique path
// so an outstanding deploy cannot open a replacement guest's credentials.
type session struct {
	// root is the directory to remove on shutdown.
	root string
	// dir holds the guest's disk, seed and credentials.
	dir string
}

// newSession reserves the workspace path exclusively. Isolated boots need no shared state.
func newSession(isolated bool) (session, error) {
	if isolated {
		dir, err := os.MkdirTemp("", "talos-qemu-")
		if err != nil {
			return session{}, fmt.Errorf("reserve isolated guest: %w", err)
		}
		return session{root: dir, dir: dir}, nil
	}
	root, err := sessionDir()
	if err != nil {
		return session{}, fmt.Errorf("locate session: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(root), 0o700); err != nil {
		return session{}, fmt.Errorf("prepare workspace output: %w", err)
	}
	if err := os.Mkdir(root, 0o700); err != nil {
		return session{}, fmt.Errorf("reserve desktop session %q: %w", root, err)
	}
	dir, err := os.MkdirTemp(root, "guest-")
	if err != nil {
		return session{}, fmt.Errorf("create guest directory: %w", errors.Join(err, os.Remove(root)))
	}
	return session{root: root, dir: dir}, nil
}

// setup publishes the running guest's port only after the first apply succeeds.
func setup(ctx context.Context, dir, overlay string, cfg config, timeout time.Duration, noApps bool, out io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	n := cfg.Network
	fmt.Fprintln(out, "Waiting for the Talos API to bootstrap the guest")
	if err := talos.Bootstrap(ctx, dir, n.DHCPStart, n.TalosHostPort); err != nil {
		return fmt.Errorf("bootstrap guest: %w", err)
	}
	fmt.Fprintln(out, "Waiting for a Ready node before applying kustomize/dev")
	client, err := deploy.Connect(dir, n.KubeHostPort)
	if err != nil {
		return fmt.Errorf("connect to fresh guest: %w", err)
	}
	if err := client.Apply(ctx, overlay, noApps, out); err != nil {
		return fmt.Errorf("deploy to fresh guest: %w", err)
	}
	port := strconv.Itoa(int(n.KubeHostPort))
	if err := os.WriteFile(filepath.Join(dir, "kube-port"), []byte(port), 0o600); err != nil {
		return fmt.Errorf("publish Kubernetes forward: %w", err)
	}
	fmt.Fprintln(out, "Desktop cluster ready. Reapply with bazel run //projects/kubernetes_desktop:deploy")
	return nil
}

// activeClient connects only to a ready session, even if the profile changed.
func activeClient() (*deploy.Client, string, error) {
	root, err := sessionDir()
	if err != nil {
		return nil, "", fmt.Errorf("locate desktop: %w", err)
	}
	guests, err := os.ReadDir(root)
	if err != nil || len(guests) != 1 || !guests[0].IsDir() {
		return nil, "", errors.New("no active desktop ready")
	}
	dir := filepath.Join(root, guests[0].Name())
	data, err := os.ReadFile(filepath.Join(dir, "kube-port"))
	if err != nil {
		return nil, "", fmt.Errorf("no active desktop ready: %w", err)
	}
	port, err := strconv.ParseUint(string(data), 10, 16)
	if err != nil {
		return nil, "", fmt.Errorf("read desktop port: %w", err)
	}
	client, err := deploy.Connect(dir, uint16(port))
	if err != nil {
		return nil, "", fmt.Errorf("connect to running guest: %w", err)
	}
	return client, dir, nil
}

// kubectlCommand passes client flags and streams through to the pinned kubectl.
func kubectlCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "kubectl [args...]",
		Short:              "Run kubectl against the running desktop guest",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := activeClient()
			if err != nil {
				return fmt.Errorf("open desktop session: %w", err)
			}
			for _, arg := range args {
				if arg == "--" {
					break // Leave remote commands such as kubectl exec -- ... untouched.
				}
				name, _, _ := strings.Cut(arg, "=")
				if name == "--kubeconfig" || name == "--server" || strings.HasPrefix(name, "-s") {
					return errors.New("the desktop session supplies the kubeconfig and server")
				}
			}
			if err := client.Kubectl(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr(), args...); err != nil {
				return fmt.Errorf("run guest client: %w", err)
			}
			return nil
		},
	}
}

// deployCommand reapplies the complete catalog to an initialized session.
func deployCommand(timeout *time.Duration) *cobra.Command {
	return &cobra.Command{
		Use:   "deploy",
		Short: "Reapply kustomize/dev to the running desktop guest",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, dir, err := activeClient()
			if err != nil {
				return fmt.Errorf("open desktop session: %w", err)
			}
			_, overlay, err := stageDesktop(dir)
			if err != nil {
				return fmt.Errorf("prepare desktop update: %w", err)
			}
			defer os.RemoveAll(overlay)
			ctx, cancel := context.WithTimeout(cmd.Context(), *timeout)
			defer cancel()
			if err := client.Apply(ctx, overlay, false, cmd.OutOrStdout()); err != nil {
				return fmt.Errorf("reapply desktop: %w", err)
			}
			return nil
		},
	}
}
