package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// main validates the four paths supplied by the ESP build action.
func main() {
	cmd := &cobra.Command{
		Use:          "esp IMAGE MTOOLS BOOTLOADER METADATA",
		Args:         cobra.ExactArgs(4),
		SilenceUsage: true,
		RunE:         build,
	}
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// build formats the Cuttlefish FAT16 volume and installs the two Android EFI files.
func build(command *cobra.Command, paths []string) error {
	image, mtools, loader, metadata := paths[0], paths[1], paths[2], paths[3]
	// One sector per cluster selects FAT16 at 16 MiB. Fix the otherwise random volume ID.
	for _, step := range [][]string{
		{"mformat", "-C", "-T", "16M", "-c", "1", "-N", "1", "::"},
		{"mmd", "::/EFI", "::/EFI/BOOT"},
		{"mcopy", loader, "::/EFI/BOOT/BOOTX64.EFI"},
		{"mcopy", metadata, "::/EFI/BOOT/prebuilt-info.txt"},
	} {
		args := append([]string{"-c", step[0], "-i", image}, step[1:]...)
		cmd := exec.CommandContext(command.Context(), mtools, args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s on %q: %w", step[0], image, err)
		}
	}
	return nil
}
