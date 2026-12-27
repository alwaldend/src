package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// pcCommand boots an ordinary UEFI PC without Cuttlefish devices or host services.
func pcCommand() *cobra.Command {
	var disk, usb string
	var headless bool
	cmd := &cobra.Command{
		Use:   "qemu-pc CODE VARS",
		Short: "Probe PC boot media with Q35, UEFI and NVMe",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, inputs []string) error {
			args, err := pcArgs(inputs, disk, usb, headless)
			if err != nil {
				return fmt.Errorf("configure PC: %w", err)
			}
			if err := foreground(cmd.Context(), args); err != nil {
				return fmt.Errorf("boot PC: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&disk, "disk", "", "Absolute path to a raw NVMe image (default blank 64 GiB)")
	cmd.Flags().StringVar(&usb, "usb", "", "Absolute path to a read-only raw USB boot image")
	cmd.Flags().BoolVar(&headless, "headless", false, "Use only the serial console")
	return cmd
}

// pcArgs prioritizes USB over NVMe and leaves media-free boots to the UEFI shell.
func pcArgs(inputs []string, disk, usb string, headless bool) ([]string, error) {
	for _, path := range []string{disk, usb} {
		if path == "" {
			continue
		}
		if !filepath.IsAbs(path) {
			return nil, fmt.Errorf("image path %q must be absolute", path)
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("inspect image %q: %w", path, err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("image %q must be a regular file", path)
		}
	}
	// A snapshot over a zero source stores only the blocks the guest writes.
	source := "file.driver=null-co,file.read-zeroes=on,file.size=64G"
	if disk != "" {
		source = "file=" + qemuPath(disk)
	}
	args := qemuBaseArgs("q35,accel=kvm", headless)
	args = append(args,
		"-drive", "if=pflash,unit=0,format=raw,readonly=on,file="+qemuPath(inputs[0]),
		"-drive", "if=pflash,unit=1,format=raw,snapshot=on,file="+qemuPath(inputs[1]),
		"-drive", "if=none,id=os,format=raw,snapshot=on,"+source,
		"-device", "nvme,drive=os,serial=graphenebook,bootindex=2",
		"-device", "VGA",
		"-device", "qemu-xhci,id=xhci",
		"-device", "usb-kbd,bus=xhci.0",
		"-device", "usb-tablet,bus=xhci.0",
		"-nic", "user,model=e1000e,restrict=on",
	)
	if usb != "" {
		args = append(args,
			"-drive", "if=none,id=usb,format=raw,readonly=on,file="+qemuPath(usb),
			"-device", "usb-storage,bus=xhci.0,drive=usb,bootindex=1",
		)
	}
	return args, nil
}
