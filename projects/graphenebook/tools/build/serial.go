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

// pcCommandLine translates the shared Android settings to single-disk boot arguments.
func pcCommandLine(partition, settings string) (string, error) {
	if partition != "boot_a" && partition != "boot_b" {
		return "", fmt.Errorf("invalid boot partition %q", partition)
	}
	// GPT stores the first three UUID fields little-endian. Linux exposes text.
	id := diskGUID(partition)
	le := binary.LittleEndian
	uuid := fmt.Sprintf("%08x-%04x-%04x-%x-%x", le.Uint32(id), le.Uint16(id[4:]), le.Uint16(id[6:]), id[8:10], id[10:])
	args := []string{serialConsole, "androidboot.boot_part_uuid=" + uuid}
	seen := map[string]bool{
		"androidboot.boot_part_uuid": true,
		"androidboot.boot_device":    true,
		"androidboot.boot_devices":   true,
	}
	for line := range strings.Lines(settings) {
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		if !strings.HasPrefix(key, "androidboot.") || value == "" || seen[key] {
			return "", fmt.Errorf("invalid or conflicting PC boot setting %q", key)
		}
		// Only plain single-token settings survive both bootconfig and cmdline parsing.
		for _, c := range line {
			if c <= ' ' || c > '~' || c == '"' || c == '\'' || c == '\\' {
				return "", fmt.Errorf("expected a single unquoted boot setting for %q", key)
			}
		}
		seen[key] = true
		args = append(args, line)
	}
	if !seen["androidboot.fstab_suffix"] {
		return "", errors.New("missing androidboot.fstab_suffix for the PC")
	}
	return strings.Join(args, " "), nil
}

// setBootCommandLine edits only the empty command line of Android's boot_img_hdr_v4.
// A GKI signature over the payload would also need to be regenerated.
func setBootCommandLine(image []byte, args string) error {
	const cmdline, signature = 44, 44 + 1536
	le := binary.LittleEndian
	if len(image) < 4096 || string(image[:8]) != "ANDROID!" ||
		le.Uint32(image[40:]) != 4 || le.Uint32(image[20:]) != signature+4 {
		return errors.New("expected an Android v4 boot header")
	}
	if le.Uint32(image[signature:]) != 0 || len(bytes.Trim(image[cmdline:signature], "\x00")) != 0 {
		return errors.New("expected no GKI signature and an empty boot command line")
	}
	if len(args) >= signature-cmdline {
		return fmt.Errorf("boot command line is %d bytes, maximum is %d", len(args), signature-cmdline-1)
	}
	copy(image[cmdline:signature], args)
	return nil
}

// configuredBoot signs a copy of the desktop boot image with the same development key.
// The pinned avbtool replaces the existing footer when adding a new one.
func configuredBoot(ctx context.Context, output, tool, key, source, cmdline string) (err error) {
	args, err := bootSigningArgs(ctx, tool, key, source)
	if err != nil {
		return fmt.Errorf("inspect desktop boot image %q: %w", source, err)
	}
	image, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read desktop boot image %q: %w", source, err)
	}
	if err := setBootCommandLine(image, cmdline); err != nil {
		return fmt.Errorf("set boot arguments in %q: %w", source, err)
	}
	dst, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create boot image %q: %w", output, err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(output))
		}
	}()
	_, writeErr := dst.Write(image)
	if err := errors.Join(writeErr, dst.Close()); err != nil {
		return fmt.Errorf("write boot image %q: %w", output, err)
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
