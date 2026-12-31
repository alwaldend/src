package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// boardInit adds the laptop's service checks to MiniDroid's own startup script.
//
//go:embed init.zenbook.rc
var boardInit []byte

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
	for i, image := range []string{"/system.img", "/vendor.img"} {
		if err := attach(image, fmt.Sprintf("/dev/loop%d", i)); err != nil {
			return fmt.Errorf("attach %q: %w", image, err)
		}
	}
	fmt.Println("GrapheneBook starting Android from RAM")
	if err := unix.Exec("/init", []string{"/init"}, nil); err != nil {
		return fmt.Errorf("execute Android init: %w", err)
	}
	return nil
}

// prepareOEM keeps the board script on a separate mount. Android moves
// mounts to the new root and deletes the original initramfs contents.
func prepareOEM() error {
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
