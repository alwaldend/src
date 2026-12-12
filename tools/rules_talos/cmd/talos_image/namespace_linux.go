package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
)

// enterImager replaces PID 1 with the imager. Its filesystem tools need
// /proc/self/fd and a working null device in the new root.
func enterImager() error {
	runtime.LockOSThread()
	if err := syscall.Mount("", "/", "", syscall.MS_REC|syscall.MS_PRIVATE, ""); err != nil {
		return fmt.Errorf("make mounts private: %w", err)
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		return fmt.Errorf("open null device: %w", err)
	}
	defer null.Close()
	if err := syscall.Chroot("."); err != nil {
		return fmt.Errorf("enter imager root: %w", err)
	}
	if err := syscall.Mount("proc", "/proc", "proc", syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, ""); err != nil {
		return fmt.Errorf("mount private procfs: %w", err)
	}
	if err := os.WriteFile(os.DevNull, nil, 0o600); err != nil {
		return fmt.Errorf("create null device mount point: %w", err)
	}
	if err := syscall.Mount(fmt.Sprintf("/proc/self/fd/%d", null.Fd()), os.DevNull, "", syscall.MS_BIND, ""); err != nil {
		return fmt.Errorf("mount null device: %w", err)
	}
	if err := syscall.Exec("/bin/imager", []string{"/bin/imager", "-"}, os.Environ()); err != nil {
		return fmt.Errorf("execute Talos imager: %w", err)
	}
	return nil
}
