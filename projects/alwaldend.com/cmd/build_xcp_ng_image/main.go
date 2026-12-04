package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"
)

// main runs the image builder with cancellation for its child processes.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	command := &cobra.Command{
		Use:          "build_xcp_ng_image OPS SERVER CONFIG DNS_CONFIG VAULT_CA VAULT_DEFAULTS XO_CONFIG OUTPUT.vhd",
		Short:        "Build a verified Nanos VHD for the local website",
		Args:         cobra.ExactArgs(8),
		SilenceUsage: true,
		RunE:         buildImage,
	}
	if err := command.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// buildImage stages an OPS build and publishes its verified VHD at the requested path.
func buildImage(command *cobra.Command, args []string) error {
	destination := args[7]
	if !filepath.IsAbs(destination) {
		destination = filepath.Join(os.Getenv("BUILD_WORKING_DIRECTORY"), destination)
	}
	destination, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve image destination: %w", err)
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("image already exists at %q", destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check image destination %q: %w", destination, err)
	}

	inputs := make([]string, len(args)-1)
	for index, value := range args[:len(inputs)] {
		absolute, err := filepath.Abs(value)
		if err != nil {
			return fmt.Errorf("resolve build input %q: %w", value, err)
		}
		inputs[index], err = filepath.EvalSymlinks(absolute)
		if err != nil {
			return fmt.Errorf("resolve build input %q: %w", absolute, err)
		}
	}
	ops, server, config := inputs[0], inputs[1], inputs[2]
	dns, ca, vaultDefaults, xoConfig := inputs[3], inputs[4], inputs[5], inputs[6]
	name, env, err := readImageSettings(config, dns, vaultDefaults)
	if err != nil {
		return fmt.Errorf("read website image settings: %w", err)
	}

	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create image output directory %q: %w", parent, err)
	}
	work, err := os.MkdirTemp(parent, ".nanos-image-")
	if err != nil {
		return fmt.Errorf("stage image build in %q: %w", parent, err)
	}
	defer func() {
		if err := os.RemoveAll(work); err != nil {
			fmt.Fprintln(command.ErrOrStderr(), "remove image build directory:", err)
		}
	}()
	home := filepath.Join(work, "home")
	if err := os.Mkdir(home, 0o700); err != nil {
		return fmt.Errorf("create OPS home: %w", err)
	}
	build := exec.CommandContext(command.Context(), ops, "build", "--config", config, server)
	build.Dir = work
	build.Env = append(build.Environ(), env...)
	build.Env = append(build.Env, "OPS_HOME="+home, "SITE_VAULT_CA="+ca, "ops_render_config=true")
	build.Stdout, build.Stderr = command.OutOrStdout(), command.ErrOrStderr()
	if err := build.Run(); err != nil {
		return fmt.Errorf("build Nanos image with OPS: %w", err)
	}

	raw := filepath.Join(home, ".ops", "images", name)
	convert := exec.CommandContext(command.Context(), xoConfig, "convert-vhd", raw, destination)
	convert.Stdout, convert.Stderr = command.OutOrStdout(), command.ErrOrStderr()
	if err := convert.Run(); err != nil {
		return fmt.Errorf("publish website VHD: %w", err)
	}
	return nil
}

// readImageSettings reads the image name and the values rendered into the OPS profile.
func readImageSettings(config, dnsPath, vaultPath string) (string, []string, error) {
	var profile struct {
		// RunConfig provides the output name used by OPS.
		RunConfig struct {
			// ImageName identifies the raw image in OPS home.
			ImageName string `json:"Imagename"`
		}
	}
	if err := readConfig(config, &profile, json.Unmarshal); err != nil {
		return "", nil, fmt.Errorf("load OPS profile: %w", err)
	}
	name := profile.RunConfig.ImageName
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		return "", nil, errors.New("OPS profile requires an image basename")
	}

	var dns struct {
		// Records contains the declared DNS records by key.
		Records map[string]struct {
			// A provides the IPv4 address for an A record.
			A struct {
				// Address is the record's IPv4 address.
				Address string
			}
		}
	}
	if err := readConfig(dnsPath, &dns, json.Unmarshal); err != nil {
		return "", nil, fmt.Errorf("load website DNS records: %w", err)
	}
	address, err := netip.ParseAddr(dns.Records["website_dc1"].A.Address)
	if err != nil || !address.Is4() {
		return "", nil, errors.New("website_dc1 requires an IPv4 A record")
	}

	var vault struct {
		// TimeServer is the NTP source shared with Vault.
		TimeServer string `yaml:"vault_time_server"`
	}
	if err := readConfig(vaultPath, &vault, yaml.Unmarshal); err != nil {
		return "", nil, fmt.Errorf("load Vault defaults: %w", err)
	}
	if vault.TimeServer == "" {
		return "", nil, errors.New("Vault defaults require vault_time_server")
	}
	return name, []string{"SITE_IPV4=" + address.String(), "SITE_NTP_SERVER=" + vault.TimeServer}, nil
}

// readConfig reads an input file and decodes the caller's configuration fields.
func readConfig(path string, value any, decode func([]byte, any) error) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}
	if err := decode(data, value); err != nil {
		return fmt.Errorf("decode %q: %w", path, err)
	}
	return nil
}
