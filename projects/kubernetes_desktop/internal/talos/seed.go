package talos

import (
	"context"
	"errors"
	"fmt"
	"io"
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

// WriteSeed creates a private NoCloud directory for the guest's first IPv4 lease.
// The caller removes the directory and any partial seed on exit.
func WriteSeed(ctx context.Context, dir string, address netip.Addr) error {
	files, err := runfiles.New()
	if err != nil {
		return fmt.Errorf("locate seed inputs: %w", err)
	}
	data, err := fs.ReadFile(files, configDir+"config.yaml")
	if err != nil {
		return fmt.Errorf("read config.yaml: %w", err)
	}
	cfg, err := parseSettings(data)
	if err != nil {
		return fmt.Errorf("load guest settings: %w", err)
	}
	metadata, err := yaml.Marshal(map[string]string{"instance-id": cfg.ClusterName})
	if err != nil {
		return fmt.Errorf("encode NoCloud metadata: %w", err)
	}
	network, err := yaml.Marshal(cfg.Network)
	if err != nil {
		return fmt.Errorf("encode NoCloud network settings: %w", err)
	}
	config, err := cfg.controlPlane(ctx, files, address)
	if err != nil {
		return fmt.Errorf("prepare control plane: %w", err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("create seed directory: %w", err)
	}
	for name, data := range map[string][]byte{"meta-data": metadata, "network-config": network, "user-data": config} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}

// controlPlane applies the desktop settings and scheduling patch to a fresh identity.
func (cfg settings) controlPlane(ctx context.Context, files *runfiles.Runfiles, address netip.Addr) ([]byte, error) {
	client, err := files.Rlocation(talosctlRunfile)
	if err != nil {
		return nil, fmt.Errorf("resolve talosctl: %w", err)
	}
	endpoint := netip.AddrPortFrom(address, cfg.APIPort)
	args := []string{
		"gen", "config", cfg.ClusterName, "https://" + endpoint.String(),
		"--install-disk", cfg.InstallDisk, "--with-cluster-discovery=" + strconv.FormatBool(cfg.ClusterDiscovery),
		"--with-docs=false", "--with-examples=false",
		"--output-types", "controlplane", "--output", "-",
	}
	for _, name := range cfg.Patches {
		path, err := files.Rlocation(configDir + name)
		if err != nil {
			return nil, fmt.Errorf("resolve %s: %w", name, err)
		}
		args = append(args, "--config-patch-control-plane", "@"+path)
	}
	cmd := exec.CommandContext(ctx, client, args...)
	cmd.Env = append(os.Environ(), files.Env()...)
	// Generator diagnostics may include rendered credentials.
	cmd.Stderr = io.Discard
	config, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("generate machine configuration with talosctl: %w", err)
	}
	if len(config) == 0 {
		return nil, errors.New("talosctl produced an empty configuration")
	}
	return config, nil
}
