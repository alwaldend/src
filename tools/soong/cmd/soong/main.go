package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// configuration carries action inputs from the Starlark rule.
type configuration struct {
	// Root is the Android source root.
	Root string
	// CheckoutLock locates a verified Repo tree when Bazel stages only its identity.
	CheckoutLock string
	// Bootstrap selects the Microfactory script instead of the platform driver.
	Bootstrap string
	// Output is the common directory of declared Bazel outputs.
	Output string
	// Artifacts lists paths relative to Android's OUT_DIR.
	Artifacts []string
	// Goals holds build goals or alternating bootstrap command and package names.
	Goals []string
	// Environment specifies the product and fixed build identity.
	Environment []string
	// Tools lists standalone executables for the private PATH.
	Tools []string
	// StateTools identifies driver scripts and adapter sources outside the checkout.
	StateTools []string
	// lock is held for the lifetime of a persistent driver invocation.
	lock *os.File
}

// main selects the one-shot launcher or the serial Bazel worker.
func main() {
	var persistent bool
	var base string
	cmd := &cobra.Command{
		Use:          "soong CONFIG",
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if persistent {
				if err := runWorker(cmd.Context(), base); err != nil {
					return fmt.Errorf("persistent worker: %w", err)
				}
				return nil
			}
			if len(args) != 1 {
				return fmt.Errorf("expected a Soong configuration")
			}
			raw := []byte(args[0])
			if strings.HasPrefix(args[0], "@") {
				content, err := os.ReadFile(args[0][1:])
				if err != nil {
					return fmt.Errorf("read parameters: %w", err)
				}
				raw = content
			}
			var cfg configuration
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return fmt.Errorf("decode Soong action: %w", err)
			}
			if err := build(cmd.Context(), cfg, "", os.Stderr); err != nil {
				return fmt.Errorf("build Android tree %q: %w", cfg.Root, err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&persistent, "persistent_worker", false, "Serve Bazel requests")
	cmd.Flags().StringVar(&base, "state-dir", "", "Existing directory for restartable worker state")
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// build refreshes temporary directories and tool links for every request.
func build(ctx context.Context, cfg configuration, retained string, log io.Writer) (err error) {
	source := cfg.Root
	if cfg.CheckoutLock != "" {
		lock, err := filepath.EvalSymlinks(cfg.CheckoutLock)
		if err != nil {
			return fmt.Errorf("resolve checkout lock: %w", err)
		}
		source = filepath.Join(filepath.Dir(lock), "checkout")
	}
	top, err := filepath.Abs(source)
	if err != nil {
		return fmt.Errorf("locate source root: %w", err)
	}
	dest, err := filepath.Abs(cfg.Output)
	if err != nil {
		return fmt.Errorf("locate output directory: %w", err)
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fmt.Errorf("create %q: %w", dest, err)
	}
	work, err := os.MkdirTemp(dest, ".soong-")
	if err != nil {
		return fmt.Errorf("create scratch under %q: %w", dest, err)
	}
	defer func() {
		if cleanup := os.RemoveAll(work); cleanup != nil {
			err = errors.Join(err, fmt.Errorf("remove %q: %w", work, cleanup))
		}
	}()
	for _, dir := range []string{"bin", "home", "tmp", "out"} {
		if err := os.Mkdir(filepath.Join(work, dir), 0o700); err != nil {
			return fmt.Errorf("create %s directory: %w", dir, err)
		}
	}
	for _, tool := range cfg.Tools {
		abs, err := filepath.Abs(tool)
		if err != nil {
			return fmt.Errorf("locate tool %q: %w", tool, err)
		}
		if err := os.Symlink(abs, filepath.Join(work, "bin", filepath.Base(tool))); err != nil {
			return fmt.Errorf("stage tool %q: %w", tool, err)
		}
	}
	out := retained
	if out == "" {
		out = filepath.Join(work, "out")
	}
	args := append([]string{"--build-mode", "--all-modules", "--dir=" + top}, cfg.Goals...)
	driver := filepath.Join(top, "build/soong/soong_ui.bash")
	if cfg.Bootstrap != "" {
		driver, err = filepath.Abs(cfg.Bootstrap)
		if err != nil {
			return fmt.Errorf("locate bootstrap script: %w", err)
		}
		args = cfg.Goals
	}
	cmd := exec.CommandContext(ctx, driver, args...)
	cmd.Dir = top
	if cfg.lock != nil {
		cmd.ExtraFiles = []*os.File{cfg.lock}
	}
	cmd.Env = append(cfg.Environment, "PATH="+work+"/bin", "HOME="+work+"/home", "TMPDIR="+work+"/tmp", "OUT_DIR="+out)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", filepath.Base(driver), err)
	}
	if err := exportFiles(dest, filepath.Base(work), retained, cfg.Artifacts); err != nil {
		return fmt.Errorf("collect Soong outputs: %w", err)
	}
	return nil
}

// exportFiles moves clean outputs on the same filesystem and copies worker artifacts.
func exportFiles(dest, work, retained string, artifacts []string) (err error) {
	root, err := os.OpenRoot(dest)
	if err != nil {
		return fmt.Errorf("open %q: %w", dest, err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close %q: %w", dest, closeErr))
		}
	}()
	source := root
	if retained != "" {
		source, err = os.OpenRoot(retained)
		if err != nil {
			return fmt.Errorf("open %q: %w", retained, err)
		}
		defer func() {
			if closeErr := source.Close(); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("close %q: %w", retained, closeErr))
			}
		}()
	}
	for _, path := range artifacts {
		if !filepath.IsLocal(path) || filepath.Clean(path) != path {
			return fmt.Errorf("invalid artifact path %q", path)
		}
		src := path
		if retained == "" {
			src = filepath.Join(work, "out", path)
		}
		info, err := source.Lstat(src)
		if err != nil {
			return fmt.Errorf("find artifact %q: %w", path, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular file for %q", path)
		}
		if err := root.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("create parent for %q: %w", path, err)
		}
		if retained != "" {
			if err := copyArtifact(source, root, path, info.Mode().Perm()); err != nil {
				return fmt.Errorf("copy %q: %w", path, err)
			}
		} else if err := root.Rename(src, path); err != nil {
			return fmt.Errorf("export %q: %w", path, err)
		}
	}
	return nil
}

// copyArtifact streams an image across filesystems without sharing writable inodes.
func copyArtifact(source, dest *os.Root, path string, mode os.FileMode) error {
	src, err := source.Open(path)
	if err != nil {
		return fmt.Errorf("open artifact: %w", err)
	}
	file, err := dest.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return fmt.Errorf("create artifact: %w", errors.Join(err, src.Close()))
	}
	_, err = io.Copy(file, src)
	if err = errors.Join(err, file.Close(), src.Close()); err != nil {
		return fmt.Errorf("write artifact: %w", err)
	}
	return nil
}
