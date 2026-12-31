package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// buildESP installs Android's bootloader directly or behind a PC-specific EFI entry.
func buildESP(ctx context.Context, image, mtools, loader, metadata, entry string) error {
	first := loader
	if entry != "" {
		first = entry
	}
	// One sector per cluster selects FAT16 at 16 MiB. Fix the otherwise random volume ID.
	steps := [][]string{
		{"mformat", "-C", "-T", "16M", "-c", "1", "-N", "1", "::"},
		{"mmd", "::/EFI", "::/EFI/BOOT"},
		{"mcopy", first, "::/EFI/BOOT/BOOTX64.EFI"},
		{"mcopy", metadata, "::/EFI/BOOT/prebuilt-info.txt"},
	}
	if entry != "" {
		steps = append(steps, []string{"mcopy", loader, "::/EFI/BOOT/GBL.EFI"})
	}
	if err := populateESP(ctx, image, mtools, steps); err != nil {
		return fmt.Errorf("populate Cuttlefish ESP: %w", err)
	}
	return nil
}

// buildUSB installs the ARM64 EFI stub and its two boot files on a single GPT volume.
func buildUSB(ctx context.Context, image, mtools, kernel, dtb, initrd string) error {
	dir, err := os.MkdirTemp(filepath.Dir(image), "usb-*")
	if err != nil {
		return fmt.Errorf("create USB staging directory: %w", err)
	}
	defer os.RemoveAll(dir)
	esp := filepath.Join(dir, "esp.img")
	// With 512-byte clusters the two FATs need eight bytes per cluster.
	// Allow 1/32 for metadata and round up to a multiple of 64 MiB.
	var payload int64
	for _, path := range []string{kernel, dtb, initrd} {
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("size USB payload %q: %w", path, err)
		}
		if info.Size() >= 1<<32 {
			return fmt.Errorf("USB payload %q exceeds the FAT32 file size limit (%d bytes)", path, info.Size())
		}
		payload += info.Size()
	}
	const unit = 64 << 20
	size := fmt.Sprintf("%dM", 64*((payload+payload/32+unit-1)/unit))
	if err := populateESP(ctx, esp, mtools, [][]string{
		{"mformat", "-C", "-T", size, "-F", "-c", "1", "-H", strconv.Itoa(firstPartitionOffset / 512), "-N", "1", "::"},
		{"mmd", "::/EFI", "::/EFI/BOOT"},
		{"mcopy", kernel, "::/EFI/BOOT/BOOTAA64.EFI"},
		{"mcopy", dtb, "::/zenbook.dtb"},
		{"mcopy", initrd, "::/initrd.cpio"},
	}); err != nil {
		return fmt.Errorf("populate Zenbook ESP: %w", err)
	}
	if err := writeDisk(ctx, image, "zenbook_usb", "", []partition{{name: "android_esp", source: esp}}); err != nil {
		return fmt.Errorf("assemble Zenbook USB disk: %w", err)
	}
	return nil
}

// populateESP runs the ordered mtools operations on an unmounted volume.
func populateESP(ctx context.Context, image, mtools string, steps [][]string) error {
	for _, step := range steps {
		args := append([]string{"-c", step[0], "-i", image}, step[1:]...)
		cmd := exec.CommandContext(ctx, mtools, args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("run %s: %w", step[0], err)
		}
	}
	return nil
}
