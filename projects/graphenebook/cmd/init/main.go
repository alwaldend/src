package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"time"
)

// main reports the diagnostic results and requests a single restart as PID 1.
func main() {
	if os.Getpid() != 1 {
		fmt.Fprintln(os.Stderr, "GrapheneBook init must run as PID 1")
		return
	}
	fmt.Println("GrapheneBook USB diagnostics")
	var kernel syscall.Utsname
	if err := syscall.Uname(&kernel); err != nil {
		fmt.Println("Kernel: uname failed:", err)
	} else {
		fmt.Printf("Kernel: %s (%s)\n", utsString(kernel.Release[:]), utsString(kernel.Machine[:]))
	}
	if err := checkBinder(); err != nil {
		fmt.Println("Binder:", err)
	} else {
		fmt.Println("Binder: ok")
	}
	const flags = syscall.MS_RDONLY | syscall.MS_NOSUID | syscall.MS_NOEXEC | syscall.MS_NODEV
	if err := syscall.Mount("sysfs", "/sys", "sysfs", flags, ""); err != nil {
		fmt.Println("Board and NVMe unavailable, sysfs mount failed:", err)
	} else {
		reportDevices(os.Stdout, os.DirFS("/sys"))
	}
	fmt.Println("GRAPHENEBOOK_READY")
	restart(os.Stdout, syscall.Reboot)
	// Returning from PID 1 would panic the kernel if the restart failed.
	for {
		time.Sleep(time.Hour)
	}
}

// restart gives the user time to read the report before signaling completion.
func restart(out io.Writer, reboot func(int) error) {
	const delay = 20 * time.Second
	fmt.Fprintln(out, "Restarting in", delay)
	time.Sleep(delay)
	if err := reboot(syscall.LINUX_REBOOT_CMD_RESTART); err != nil {
		fmt.Fprintln(out, "Restart failed:", err)
	}
}

// utsString decodes a NUL-terminated uname field on Linux architectures with signed or unsigned char.
func utsString[T int8 | uint8](field []T) string {
	var s strings.Builder
	for _, c := range field {
		if c == 0 {
			break
		}
		s.WriteByte(byte(c))
	}
	return s.String()
}

// checkBinder checks that BinderFS can expose its control device in RAM.
func checkBinder() error {
	if err := syscall.Mount("binder", "/binder", "binder", syscall.MS_NOSUID|syscall.MS_NOEXEC, ""); err != nil {
		return fmt.Errorf("mount binderfs: %w", err)
	}
	control, err := os.Open("/binder/binder-control")
	if err != nil {
		return fmt.Errorf("open Binder control: %w", err)
	}
	if err := control.Close(); err != nil {
		return fmt.Errorf("close Binder control: %w", err)
	}
	return nil
}

// reportDevices allows five seconds for PCIe discovery and reports the first NVMe namespace.
func reportDevices(out io.Writer, sys fs.FS) {
	model, err := fs.ReadFile(sys, "firmware/devicetree/base/model")
	if err != nil {
		fmt.Fprintln(out, "Board:", err)
	} else {
		fmt.Fprintln(out, "Board:", strings.TrimRight(string(model), "\x00\n"))
	}
	const interval = 250 * time.Millisecond
	for elapsed := time.Duration(0); elapsed <= 5*time.Second; elapsed += interval {
		if elapsed > 0 {
			time.Sleep(interval)
		}
		disks, err := fs.ReadDir(sys, "block")
		if err != nil {
			fmt.Fprintln(out, "NVMe:", err)
			return
		}
		for _, disk := range disks {
			if strings.HasPrefix(disk.Name(), "nvme") {
				fmt.Fprintln(out, "NVMe:", disk.Name())
				return
			}
		}
	}
	fmt.Fprintln(out, "NVMe: none detected")
}
