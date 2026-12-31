package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// main runs only as the initial process in the USB initramfs.
func main() {
	if os.Getpid() != 1 {
		fmt.Fprintln(os.Stderr, "ramboot must run as PID 1")
		os.Exit(1)
	}
	if err := boot(); err != nil {
		fmt.Fprintln(os.Stderr, "GrapheneBook Android boot failed:", err)
	}
	// Preserve the diagnostic instead of letting PID 1 exit and panic.
	for {
		time.Sleep(time.Hour)
	}
}

// boot uses only the loop nodes and images supplied in the board archive.
func boot() error {
	if err := prepareOEM(); err != nil {
		return fmt.Errorf("prepare board configuration: %w", err)
	}
	table, err := os.ReadFile("/fstab.zenbook")
	if err != nil {
		return fmt.Errorf("read board fstab: %w", err)
	}
	if err := attachPartitions(string(table), attach); err != nil {
		return fmt.Errorf("prepare Android partitions: %w", err)
	}
	fmt.Println("GrapheneBook starting Android from RAM")
	if err := unix.Exec("/init", []string{"/init"}, nil); err != nil {
		return fmt.Errorf("execute Android init: %w", err)
	}
	return nil
}

// attachPartitions follows the same loop assignments as Android first-stage
// init. Each top-level mount point names one image in the EFI archive.
func attachPartitions(table string, bind func(string, string) error) error {
	for line := range strings.SplitSeq(table, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) < 3 {
			return fmt.Errorf("incomplete fstab entry %q", line)
		}
		if fields[0] == "tmpfs" && fields[2] == "tmpfs" {
			continue
		}
		index, ok := strings.CutPrefix(fields[0], "/dev/block/loop")
		if _, err := strconv.ParseUint(index, 10, 32); !ok || err != nil {
			return fmt.Errorf("expected a loop device, got %q", fields[0])
		}
		mount := fields[1]
		if mount == "/" || filepath.Dir(mount) != "/" || filepath.Clean(mount) != mount {
			return fmt.Errorf("invalid partition mount point %q", mount)
		}
		if err := bind(mount+".img", "/dev/loop"+index); err != nil {
			return fmt.Errorf("attach %q: %w", mount, err)
		}
	}
	return nil
}

// prepareOEM keeps the board script on a separate mount. Android moves
// mounts to the new root and deletes the original initramfs contents.
func prepareOEM() error {
	boardInit, err := os.ReadFile("/init.zenbook.rc")
	if err != nil {
		return fmt.Errorf("read init script: %w", err)
	}
	const flags = unix.MS_NODEV | unix.MS_NOEXEC | unix.MS_NOSUID
	if err := unix.Mount("tmpfs", "/oem", "tmpfs", flags, "mode=0755"); err != nil {
		return fmt.Errorf("mount /oem: %w", err)
	}
	if err := os.WriteFile("/oem/init.zenbook.rc", boardInit, 0o444); err != nil {
		return fmt.Errorf("write init script: %w", err)
	}
	if err := unix.Mount("tmpfs", "/oem", "tmpfs", flags|unix.MS_REMOUNT|unix.MS_RDONLY, ""); err != nil {
		return fmt.Errorf("make /oem read-only: %w", err)
	}
	return nil
}

// attach pins the backing file until reboot, even after init frees the ramdisk.
func attach(image, device string) (err error) {
	backing, err := os.Open(image)
	if err != nil {
		return fmt.Errorf("open image %q: %w", image, err)
	}
	defer func() {
		if closeErr := backing.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close image %q: %w", image, closeErr))
		}
	}()
	loop, err := os.Open(device)
	if err != nil {
		return fmt.Errorf("open loop device %q: %w", device, err)
	}
	config := unix.LoopConfig{
		Fd:   uint32(backing.Fd()),
		Info: unix.LoopInfo64{Flags: unix.LO_FLAGS_READ_ONLY},
	}
	err = unix.IoctlLoopConfigure(int(loop.Fd()), &config)
	if err = errors.Join(err, loop.Close()); err != nil {
		return fmt.Errorf("configure read-only loop device %q: %w", device, err)
	}
	return nil
}
