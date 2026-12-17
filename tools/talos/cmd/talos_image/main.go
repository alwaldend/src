package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// main dispatches the Bazel action and its private namespace entry point.
func main() {
	if len(os.Args) == 2 && os.Args[1] == "enter" && os.Getpid() == 1 {
		fmt.Fprintln(os.Stderr, enterImager())
		os.Exit(1)
	}
	cmd := &cobra.Command{
		Use:          "talos_image TAR COREUTILS IMAGER PLATFORM ARCH OUTPUT [INSTALLER_BASE] [EXTENSION...]",
		Args:         cobra.MinimumNArgs(6),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := build(cmd.Context(), args[0], args[1], args[2], args[3], args[4], args[5], args[6:]); err != nil {
				return fmt.Errorf("assemble Talos image: %w", err)
			}
			return nil
		},
	}
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// build stages the single-layer imager next to the output for an atomic rename.
func build(ctx context.Context, tar, coreutils, layout, platform, arch, output string, extensions []string) (err error) {
	layer, config, err := readImager(layout)
	if err != nil {
		return fmt.Errorf("load imager %q: %w", layout, err)
	}
	root, err := os.MkdirTemp(filepath.Dir(output), ".talos-")
	if err != nil {
		return fmt.Errorf("create imager root: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(root); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove imager root %q: %w", root, cleanupErr))
		}
	}()
	extract := exec.CommandContext(ctx, tar, "-xf", layer, "-C", root, "--no-same-owner")
	extract.Stderr = os.Stderr
	if err := extract.Run(); err != nil {
		return fmt.Errorf("extract imager layer %q: %w", layer, err)
	}
	// Some upstream directories lack the search permission needed to
	// remove their contents when the action finishes.
	chmod := exec.CommandContext(ctx, coreutils, "chmod", "-R", "u+rwX", root)
	chmod.Stderr = os.Stderr
	if err := chmod.Run(); err != nil {
		return fmt.Errorf("make temporary imager tree removable: %w", err)
	}
	if err := os.Mkdir(filepath.Join(root, "out"), 0o755); err != nil {
		return fmt.Errorf("create imager output directory: %w", err)
	}
	installer := strings.HasSuffix(output, ".tar")
	profile, err := stageProfile(ctx, coreutils, root, platform, arch, config.Config.Labels[versionLabel], extensions, installer)
	if err != nil {
		return fmt.Errorf("prepare %s/%s profile: %w", platform, arch, err)
	}
	if err := runImager(ctx, root, config, profile); err != nil {
		return fmt.Errorf("build %s/%s image: %w", platform, arch, err)
	}
	disk := filepath.Join(root, "out", platform+"-"+arch+".raw.xz")
	if installer {
		disk = filepath.Join(root, "out", "installer-"+arch+".tar")
	}
	if err := os.Rename(disk, output); err != nil {
		return fmt.Errorf("export image %q: %w", output, err)
	}
	return nil
}

// stageProfile makes extensions available by local path inside the imager.
func stageProfile(ctx context.Context, coreutils, root, platform, arch, version string, extensions []string, installer bool) ([]byte, error) {
	if err := os.Mkdir(filepath.Join(root, "extensions"), 0o755); err != nil {
		return nil, fmt.Errorf("create extension directory: %w", err)
	}
	inputs := make([]map[string]string, 0, len(extensions))
	for i, layout := range extensions {
		path := "/extensions/" + strconv.Itoa(i)
		// Materialize sandbox symlinks before the imager changes root.
		copyLayout := exec.CommandContext(ctx, coreutils, "cp", "-RL", layout, filepath.Join(root, path))
		copyLayout.Stderr = os.Stderr
		if err := copyLayout.Run(); err != nil {
			return nil, fmt.Errorf("stage extension %q: %w", layout, err)
		}
		inputs = append(inputs, map[string]string{"ociPath": path})
	}
	baseProfile := platform
	input := map[string]any{"systemExtensions": inputs}
	output := map[string]string{"outFormat": ".xz"}
	if installer {
		baseProfile = "installer"
		if len(inputs) == 0 {
			return nil, fmt.Errorf("installer base is required")
		}
		_, base, err := readImager(extensions[0])
		if err != nil {
			return nil, fmt.Errorf("inspect installer base: %w", err)
		}
		if base.Config.Labels[versionLabel] != version || base.Architecture != arch {
			return nil, fmt.Errorf("installer base must match %s/%s", version, arch)
		}
		// The imager uses the reference to name its tarball entry, and OCIPath for all content.
		inputs[0]["imageRef"] = "ghcr.io/siderolabs/installer-base:" + version
		input["baseInstaller"] = inputs[0]
		input["systemExtensions"] = inputs[1:]
		output["outFormat"] = "raw"
	}
	profile, err := json.Marshal(map[string]any{
		"baseProfileName": baseProfile,
		"platform":        platform,
		"arch":            arch,
		"version":         version,
		"input":           input,
		"output":          output,
	})
	if err != nil {
		return nil, fmt.Errorf("encode imager profile: %w", err)
	}
	return profile, nil
}

// runImager maps only the calling user and group to root in an isolated child.
func runImager(ctx context.Context, root string, config imageConfig, profile []byte) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate namespace entry point: %w", err)
	}
	cmd := exec.CommandContext(ctx, self, "enter")
	cmd.Dir = root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(profile), os.Stdout, os.Stderr
	cmd.Env = []string{
		"PATH=/usr/bin:/bin",
		"VERSION=" + config.Config.Labels[versionLabel],
		"SOURCE_DATE_EPOCH=" + strconv.FormatInt(config.Created.Unix(), 10),
		"DETERMINISTIC_SEED=1",
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:  syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNET,
		UidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getuid(), Size: 1}},
		GidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getgid(), Size: 1}},
		Pdeathsig:   syscall.SIGKILL,
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run imager in private Linux namespaces: %w", err)
	}
	return nil
}
