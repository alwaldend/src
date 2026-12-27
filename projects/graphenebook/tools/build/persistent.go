package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
)

// bootEnvironment matches Cuttlefish's 4 KiB mkenvimage_slim format.
// The first virtio disk holds the EFI loader on partition one.
func bootEnvironment() []byte {
	const command = "uenvcmd=setenv bootargs \"$cbootargs console=ttyS0,115200 earlycon=uart8250,io,0x3f8 pnpacpi=off\" && " +
		"load virtio 0:1 ${loadaddr} efi/boot/bootx64.efi && bootefi ${loadaddr} ${fdtcontroladdr}"
	image := bytes.Repeat([]byte{0xff}, 4096)
	copy(image[4:], command+"\x00\x00")
	binary.LittleEndian.PutUint32(image, crc32.ChecksumIEEE(image[4:]))
	return image
}

// persistentDisk signs the two firmware inputs and chains them to the
// development root of trust used by Cuttlefish's QEMU U-Boot.
func persistentDisk(ctx context.Context, output, avbtool, key, pubkey, config, osSlot, stateSlot string) (err error) {
	data, err := os.ReadFile(config)
	if err != nil {
		return fmt.Errorf("read bootconfig %q: %w", config, err)
	}
	devices := fmt.Sprintf("androidboot.boot_devices=pci0000:00/0000:00:%s.0,pci0000:00/0000:00:%s.0\n", osSlot, stateSlot)
	dir, err := os.MkdirTemp(filepath.Dir(output), ".persistent-*")
	if err != nil {
		return fmt.Errorf("create signing directory: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	sign := func(args ...string) error {
		cmd := exec.CommandContext(ctx, avbtool, append(args, "--algorithm", "SHA256_RSA4096", "--key", key)...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("run avbtool %s: %w", args[0], err)
		}
		return nil
	}
	path := func(name string) string { return filepath.Join(dir, name+".img") }
	for _, part := range []struct {
		name string
		data []byte
	}{
		{"uboot_env", bootEnvironment()},
		{"bootconfig", append([]byte(devices), data...)},
	} {
		if err := os.WriteFile(path(part.name), part.data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", part.name, err)
		}
		// avbtool otherwise picks a new random salt for identical inputs.
		salt := fmt.Sprintf("%x", sha256.Sum256(part.data))
		if err := sign("add_hash_footer", "--image", path(part.name), "--partition_name", part.name,
			"--dynamic_partition_size", "--salt", salt); err != nil {
			return fmt.Errorf("sign %s: %w", part.name, err)
		}
	}
	if err := sign("make_vbmeta_image", "--output", path("vbmeta"), "--padding_size", "65536",
		"--chain_partition", "uboot_env:1:"+pubkey, "--chain_partition", "bootconfig:2:"+pubkey); err != nil {
		return fmt.Errorf("sign persistent vbmeta: %w", err)
	}
	if err := writeDisk(ctx, output, "persistent", "", []partition{
		{name: "uboot_env", source: path("uboot_env")},
		{name: "vbmeta", source: path("vbmeta")},
		{name: "frp", size: 1 << 20},
		{name: "bootconfig", source: path("bootconfig")},
	}); err != nil {
		return fmt.Errorf("assemble persistent partitions: %w", err)
	}
	return nil
}
