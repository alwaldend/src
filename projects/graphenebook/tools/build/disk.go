package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// layout follows AndroidEfiLoaderCompositeDiskConfig in Cuttlefish's disk_flags.cc.
// Only the PC variant supplies a different boot image for each slot.
func layout(esp string, desktop []string) ([]partition, error) {
	files := make(map[string]string, len(desktop))
	for _, path := range desktop {
		name := filepath.Base(path)
		if _, ok := files[name]; ok {
			return nil, fmt.Errorf("duplicate desktop input %q", name)
		}
		files[name] = path
	}
	if files["boot.img"] != "" {
		if files["boot_a.img"] != "" || files["boot_b.img"] != "" {
			return nil, errors.New("cannot mix shared and slot-specific boot images")
		}
		files["boot_a.img"], files["boot_b.img"] = files["boot.img"], files["boot.img"]
	}
	parts := []partition{
		{name: "android_esp", source: esp},
		{name: "misc", size: 1 << 20},
		{name: "boot_a", source: files["boot_a.img"]},
		{name: "boot_b", source: files["boot_b.img"]},
	}
	for _, name := range []string{
		"init_boot", "vendor_boot", "vbmeta", "vbmeta_system",
		"vbmeta_vendor_dlkm", "vbmeta_system_dlkm",
	} {
		for _, slot := range []string{"_a", "_b"} {
			parts = append(parts, partition{name: name + slot, source: files[name+".img"]})
		}
	}
	parts = append(parts,
		partition{name: "super", source: files["super.img"]},
		partition{name: "userdata", source: files["userdata.img"]},
		partition{name: "metadata", size: 64 << 20},
	)
	for _, part := range parts {
		if part.source == "" && part.size == 0 {
			return nil, fmt.Errorf("missing image for %q", part.name)
		}
	}
	return parts, nil
}

// assemble maps the desktop artifacts to the Cuttlefish EFI partition order.
func assemble(ctx context.Context, output, converter, esp string, desktop []string) error {
	parts, err := layout(esp, desktop)
	if err != nil {
		return fmt.Errorf("plan partitions: %w", err)
	}
	if err := writeDisk(ctx, output, "disk", converter, parts); err != nil {
		return fmt.Errorf("assemble Android disk: %w", err)
	}
	return nil
}

// writeDisk populates a new GPT and removes the file on failure.
func writeDisk(ctx context.Context, output, identity, converter string, parts []partition) (err error) {
	disk, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create disk %q: %w", output, err)
	}
	defer func() {
		if closeErr := disk.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close disk: %w", closeErr))
		}
		if err != nil {
			err = errors.Join(err, os.Remove(output))
		}
	}()

	// simg2img truncates its destination. Reuse a single private file for both images.
	var scratch string
	if converter != "" {
		scratch, err = os.MkdirTemp(filepath.Dir(output), ".raw-*")
		if err != nil {
			return fmt.Errorf("create expansion directory: %w", err)
		}
		defer func() { err = errors.Join(err, os.RemoveAll(scratch)) }()
	}
	offset := int64(firstPartitionOffset)
	for i := range parts {
		p := &parts[i]
		p.offset = offset
		src := p.source
		if p.name == "super" || p.name == "userdata" {
			raw := filepath.Join(scratch, "partition.img")
			cmd := exec.CommandContext(ctx, converter, src, raw)
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("expand %q: %w", src, err)
			}
			src = raw
		}
		if src != "" {
			size, err := copyPartition(disk, offset, src)
			if err != nil {
				return fmt.Errorf("populate %q: %w", p.name, err)
			}
			p.size = (size + 4095) &^ 4095
		}
		offset += p.size
	}
	if err := writeGPT(disk, identity, parts); err != nil {
		return fmt.Errorf("finish partition table: %w", err)
	}
	return nil
}

// copyPartition leaves zero regions as holes in the new disk, including
// any zero-filled chunks that simg2img explicitly wrote to the raw file.
func copyPartition(disk *os.File, offset int64, path string) (size int64, err error) {
	src, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open %q: %w", path, err)
	}
	defer func() {
		if closeErr := src.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close %q: %w", path, closeErr))
		}
	}()
	buf := make([]byte, 1<<20)
	zeros := make([]byte, len(buf))
	for {
		n, readErr := src.Read(buf)
		if !bytes.Equal(buf[:n], zeros[:n]) {
			if _, err := disk.WriteAt(buf[:n], offset+size); err != nil {
				return 0, fmt.Errorf("write data from %q: %w", path, err)
			}
		}
		size += int64(n)
		if readErr == io.EOF {
			return size, nil
		}
		if readErr != nil {
			return 0, fmt.Errorf("read %q: %w", path, readErr)
		}
	}
}
