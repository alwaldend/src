package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"git.alwaldend.com/alwaldend/src/projects/kubernetes_desktop/internal/talos"
	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/spf13/cobra"
)

// imageCacheRunfile supplies the image server started by the QEMU binary.
var imageCacheRunfile string

// manifestsRunfile stages the development resources pinned to the built images.
var manifestsRunfile string

// main lets the launcher clean up the guest disk on interruption.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGHUP, syscall.SIGTERM)
	defer stop()
	if err := newCommand().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// newCommand boots a writable disk copy with a private seed supplied by Talos.
func newCommand() *cobra.Command {
	var firmware string
	var headless, isolated, noApps bool
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:          "qemu DISK",
		Short:        "Boot a disposable Talos guest",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			files, err := runfiles.New()
			if err != nil {
				return fmt.Errorf("locate guest files: %w", err)
			}
			data, err := fs.ReadFile(files, "com_alwaldend_src/projects/kubernetes_desktop/qemu/config.yaml")
			if err != nil {
				return fmt.Errorf("read qemu/config.yaml: %w", err)
			}
			cfg, err := parseConfig(data)
			if err != nil {
				return fmt.Errorf("load qemu/config.yaml: %w", err)
			}
			if isolated {
				cfg.Network.Isolated = &isolated
			}
			if *cfg.Network.Isolated {
				fmt.Fprintln(cmd.ErrOrStderr(), "Isolated Talos boot. Kubernetes bootstrap and deployment are disabled.")
			}
			disk, err := files.Rlocation(args[0])
			if err != nil {
				return fmt.Errorf("resolve guest disk: %w", err)
			}
			guest, err := newSession(*cfg.Network.Isolated)
			if err != nil {
				return fmt.Errorf("create guest directory: %w", err)
			}
			defer func() {
				if cleanup := os.RemoveAll(guest.root); cleanup != nil {
					err = errors.Join(err, fmt.Errorf("remove guest directory: %w", cleanup))
				}
			}()
			dir := guest.dir
			apiPort, err := talos.WriteSeed(cmd.Context(), filepath.Join(dir, "seed"), cfg.Network.DHCPStart)
			if err != nil {
				return fmt.Errorf("prepare NoCloud seed: %w", err)
			}
			if err := unpack(cmd.Context(), disk, filepath.Join(dir, "disk.raw"), cfg.DiskGiB); err != nil {
				return fmt.Errorf("prepare guest disk: %w", err)
			}
			if err := runGuest(cmd, dir, firmware, headless, noApps, cfg, apiPort, timeout); err != nil {
				return fmt.Errorf("boot Talos: %w", err)
			}
			return nil
		},
	}
	cmd.PersistentFlags().DurationVar(&timeout, "timeout", 20*time.Minute, "Time allowed for cluster startup or redeployment")
	cmd.Flags().BoolVar(&isolated, "isolated", false, "Boot Talos without external networking, bootstrap or deployment")
	cmd.AddCommand(deployCommand(&timeout), kubectlCommand())
	cmd.Flags().BoolVar(&noApps, "no-apps", false, "Start GNOME with an empty application catalog")
	cmd.Flags().BoolVar(&headless, "headless", false, "Use only the serial console")
	cmd.Flags().StringVar(&firmware, "firmware", "/usr/share/edk2/ovmf/OVMF.stateless.fd", "Path to a combined x86-64 OVMF firmware image")
	return cmd
}

// runGuest keeps QEMU alive after deployment and cancels setup if the guest exits.
func runGuest(cmd *cobra.Command, dir, firmware string, headless, noApps bool, cfg config, apiPort uint16, timeout time.Duration) (result error) {
	bios, err := filepath.Abs(firmware)
	if err != nil {
		return fmt.Errorf("resolve firmware %q: %w", firmware, err)
	}
	args := cfg.args(bios, apiPort)
	if headless || os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		args = append(args, "-display", "none")
	}
	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()
	var cache, overlay string
	if !*cfg.Network.Isolated {
		cache, overlay, err = stageDesktop(dir)
		if err != nil {
			return fmt.Errorf("prepare initial desktop: %w", err)
		}
		defer os.RemoveAll(overlay)
		stopped := make(chan error, 1)
		go func() {
			stopped <- talos.ServeImages(ctx, dir, cache)
			cancel()
		}()
		defer func() {
			cancel()
			result = errors.Join(result, <-stopped)
		}()
	}
	guest := exec.CommandContext(ctx, "qemu-system-x86_64", args...)
	// Give QEMU time to restore the serial terminal before forcing it to exit.
	guest.Cancel = func() error { return guest.Process.Signal(syscall.SIGTERM) }
	guest.WaitDelay = 5 * time.Second
	guest.Dir = dir
	guest.Stdin, guest.Stdout, guest.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	if err := guest.Start(); err != nil {
		return fmt.Errorf("start QEMU: %w", err)
	}
	done := make(chan error, 1)
	go func() {
		err := guest.Wait()
		cancel()
		done <- err
	}()
	if !*cfg.Network.Isolated {
		if err := setup(ctx, dir, overlay, cfg, timeout, noApps, cmd.ErrOrStderr()); err != nil && ctx.Err() == nil {
			cancel()
			<-done
			return fmt.Errorf("set up desktop: %w", err)
		}
	}
	if err := <-done; err != nil {
		return fmt.Errorf("wait for QEMU: %w", err)
	}
	return nil
}

// unpack gives the guest a fresh raw disk without keeping the expanded image in memory.
func unpack(ctx context.Context, image, path string, diskGiB uint32) error {
	disk, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create %q: %w", path, err)
	}
	xz := exec.CommandContext(ctx, "xz", "--decompress", "--stdout", "--", image)
	xz.Stdout, xz.Stderr = disk, os.Stderr
	if err := errors.Join(xz.Run(), disk.Close()); err != nil {
		return fmt.Errorf("decompress %q: %w", image, err)
	}
	// Leave room for Talos to provision STATE and EPHEMERAL on first boot.
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect guest disk: %w", err)
	}
	size := int64(diskGiB) << 30
	if info.Size() > size {
		return fmt.Errorf("diskGiB %d is smaller than the base image", diskGiB)
	}
	if err := os.Truncate(path, size); err != nil {
		return fmt.Errorf("expand guest disk: %w", err)
	}
	return nil
}
