package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// serialConsole connects the early and normal Linux consoles to QEMU's COM1.
const serialConsole = "console=ttyS0,115200 earlycon=uart8250,io,0x3f8"

// setSerialConsole edits only the empty command line of Android's boot_img_hdr_v4.
// A GKI signature over the payload would also need to be regenerated.
func setSerialConsole(image []byte) error {
	const cmdline, signature = 44, 44 + 1536
	le := binary.LittleEndian
	if len(image) < 4096 || string(image[:8]) != "ANDROID!" ||
		le.Uint32(image[40:]) != 4 || le.Uint32(image[20:]) != signature+4 {
		return errors.New("expected an Android v4 boot header")
	}
	if le.Uint32(image[signature:]) != 0 || len(bytes.Trim(image[cmdline:signature], "\x00")) != 0 {
		return errors.New("expected no GKI signature and an empty boot command line")
	}
	copy(image[cmdline:signature], serialConsole)
	return nil
}

// serialBoot signs a copy of the desktop boot image with the same development key.
// The pinned avbtool replaces the existing footer when adding a new one.
func serialBoot(ctx context.Context, output, tool, key, source string) (err error) {
	args, err := bootSigningArgs(ctx, tool, key, source)
	if err != nil {
		return fmt.Errorf("inspect desktop boot image %q: %w", source, err)
	}
	image, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read desktop boot image %q: %w", source, err)
	}
	if err := setSerialConsole(image); err != nil {
		return fmt.Errorf("enable serial output in %q: %w", source, err)
	}
	dst, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create serial boot image %q: %w", output, err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(output))
		}
	}()
	_, writeErr := dst.Write(image)
	if err := errors.Join(writeErr, dst.Close()); err != nil {
		return fmt.Errorf("write serial boot image %q: %w", output, err)
	}
	sign := exec.CommandContext(ctx, tool, append(args, "--image", output, "--partition_size", strconv.Itoa(len(image)))...)
	sign.Stderr = os.Stderr
	if err := sign.Run(); err != nil {
		return fmt.Errorf("sign boot image %q: %w", output, err)
	}
	return nil
}

// bootSigningArgs carries forward the desktop's rollback index, salt and build properties.
func bootSigningArgs(ctx context.Context, tool, key, source string) ([]string, error) {
	verify := exec.CommandContext(ctx, tool, "verify_image", "--image", source, "--key", key)
	verify.Stderr = os.Stderr
	if err := verify.Run(); err != nil {
		return nil, fmt.Errorf("verify boot signature: %w", err)
	}
	info, err := exec.CommandContext(ctx, tool, "info_image", "--image", source).Output()
	if err != nil {
		return nil, fmt.Errorf("read boot metadata: %w", err)
	}
	args := []string{"add_hash_footer", "--partition_name", "boot", "--algorithm", "SHA256_RSA4096", "--key", key}
	var rollback, salt string
	for line := range strings.Lines(string(info)) {
		field, value, _ := strings.Cut(strings.TrimSpace(line), ":")
		value = strings.TrimSpace(value)
		switch field {
		case "Rollback Index":
			rollback = value
		case "Salt":
			salt = value
		case "Prop":
			name, quoted, ok := strings.Cut(value, " -> '")
			if !ok || !strings.HasSuffix(quoted, "'") {
				return nil, fmt.Errorf("unexpected boot property %q", value)
			}
			args = append(args, "--prop", name+":"+strings.TrimSuffix(quoted, "'"))
		}
	}
	if rollback == "" || salt == "" {
		return nil, errors.New("missing boot rollback index or salt")
	}
	return append(args, "--rollback_index", rollback, "--salt", salt), nil
}
