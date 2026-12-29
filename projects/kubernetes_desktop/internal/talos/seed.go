package talos

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/goccy/go-yaml"
)

// configDir is the runfiles directory of the project's public seed inputs.
const configDir = "com_alwaldend_src/projects/kubernetes_desktop/talos/"

// talosctlRunfile identifies the pinned client selected by Bazel.
var talosctlRunfile string

// settings holds the public inputs for one NoCloud guest.
type settings struct {
	// ClusterName also identifies the disposable NoCloud instance.
	ClusterName string `yaml:"clusterName"`
	// APIPort is the Kubernetes API port on the guest's first lease.
	APIPort uint16 `yaml:"apiPort"`
	// Patches lists local machine configuration patches in application order.
	Patches []string `yaml:"patches"`
	// InstallDisk is the writable guest drive.
	InstallDisk string `yaml:"installDisk"`
	// ClusterDiscovery controls Talos discovery for this cluster.
	ClusterDiscovery bool `yaml:"clusterDiscovery"`
	// Network is passed through to the NoCloud network-config file.
	Network map[string]any `yaml:"network"`
}

// parseSettings rejects incomplete or unknown options before generating credentials.
func parseSettings(data []byte) (settings, error) {
	var cfg settings
	if err := yaml.UnmarshalWithOptions(data, &cfg, yaml.Strict()); err != nil {
		return settings{}, fmt.Errorf("decode config.yaml: %w", err)
	}
	if cfg.ClusterName == "" || cfg.APIPort == 0 || cfg.InstallDisk == "" || len(cfg.Network) == 0 {
		return settings{}, errors.New("config.yaml requires clusterName, apiPort, installDisk and network")
	}
	if len(cfg.Patches) == 0 {
		return settings{}, errors.New("config.yaml requires an ordered list of patches")
	}
	for _, name := range cfg.Patches {
		if filepath.Base(name) != name || !strings.HasSuffix(name, ".yaml") || name == "config.yaml" {
			return settings{}, fmt.Errorf("expected a local YAML patch filename, got %q", name)
		}
	}
	return cfg, nil
}

// WriteSeed creates the NoCloud directory, keeps the matching talosconfig
// in its private parent and returns the guest Kubernetes API port.
func WriteSeed(ctx context.Context, dir string, address netip.Addr) (uint16, error) {
	files, err := runfiles.New()
	if err != nil {
		return 0, fmt.Errorf("locate seed inputs: %w", err)
	}
	data, err := fs.ReadFile(files, configDir+"config.yaml")
	if err != nil {
		return 0, fmt.Errorf("read config.yaml: %w", err)
	}
	cfg, err := parseSettings(data)
	if err != nil {
		return 0, fmt.Errorf("load guest settings: %w", err)
	}
	metadata, err := yaml.Marshal(map[string]string{"instance-id": cfg.ClusterName})
	if err != nil {
		return 0, fmt.Errorf("encode NoCloud metadata: %w", err)
	}
	network, err := yaml.Marshal(cfg.Network)
	if err != nil {
		return 0, fmt.Errorf("encode NoCloud network settings: %w", err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return 0, fmt.Errorf("create seed directory: %w", err)
	}
	session := filepath.Dir(dir)
	if err := cfg.controlPlane(ctx, files, session, address); err != nil {
		return 0, fmt.Errorf("prepare control plane: %w", err)
	}
	// talosctl uses the process umask when creating these private files.
	for _, name := range []string{"talosconfig", "controlplane.yaml"} {
		if err := os.Chmod(filepath.Join(session, name), 0o600); err != nil {
			return 0, fmt.Errorf("restrict %s permissions: %w", name, err)
		}
	}
	if err := os.Rename(filepath.Join(session, "controlplane.yaml"), filepath.Join(dir, "user-data")); err != nil {
		return 0, fmt.Errorf("install NoCloud user-data: %w", err)
	}
	for name, data := range map[string][]byte{"meta-data": metadata, "network-config": network} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return 0, fmt.Errorf("write %s: %w", name, err)
		}
	}
	return cfg.APIPort, nil
}

// controlPlane generates both sides of one identity with loopback API certificates.
func (cfg settings) controlPlane(ctx context.Context, files *runfiles.Runfiles, session string, address netip.Addr) error {
	client, err := files.Rlocation(talosctlRunfile)
	if err != nil {
		return fmt.Errorf("resolve talosctl: %w", err)
	}
	endpoint := netip.AddrPortFrom(address, cfg.APIPort)
	args := []string{
		"gen", "config", cfg.ClusterName, "https://" + endpoint.String(),
		"--install-disk", cfg.InstallDisk, "--with-cluster-discovery=" + strconv.FormatBool(cfg.ClusterDiscovery),
		"--with-docs=false", "--with-examples=false",
		"--additional-sans", "127.0.0.1",
		"--output-types", "controlplane,talosconfig", "--output", session,
	}
	for _, name := range cfg.Patches {
		path, err := files.Rlocation(configDir + name)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", name, err)
		}
		args = append(args, "--config-patch-control-plane", "@"+path)
	}
	// The endpoint alone does not set the port that kube-apiserver binds.
	listener := fmt.Sprintf("apiVersion: v1alpha1\nkind: KubeAPIServerConfig\napiPort: %d", cfg.APIPort)
	args = append(args, "--config-patch-control-plane", listener)
	cmd := exec.CommandContext(ctx, client, args...)
	cmd.Env = append(os.Environ(), files.Env()...)
	// Leave stdout and stderr disconnected because diagnostics may contain credentials.
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("generate machine configuration with talosctl: %w", err)
	}
	return nil
}
