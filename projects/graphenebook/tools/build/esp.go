package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

// buildESP formats the Cuttlefish FAT16 volume and installs the two Android EFI files.
func buildESP(ctx context.Context, image, mtools, loader, metadata string) error {
	// One sector per cluster selects FAT16 at 16 MiB. Fix the otherwise random volume ID.
	for _, step := range [][]string{
		{"mformat", "-C", "-T", "16M", "-c", "1", "-N", "1", "::"},
		{"mmd", "::/EFI", "::/EFI/BOOT"},
		{"mcopy", loader, "::/EFI/BOOT/BOOTX64.EFI"},
		{"mcopy", metadata, "::/EFI/BOOT/prebuilt-info.txt"},
	} {
		args := append([]string{"-c", step[0], "-i", image}, step[1:]...)
		cmd := exec.CommandContext(ctx, mtools, args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("run %s: %w", step[0], err)
		}
	}
	return nil
}
