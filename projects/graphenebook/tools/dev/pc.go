package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// pcCommand boots an ordinary UEFI PC without Cuttlefish devices or host services.
func pcCommand() *cobra.Command {
	var disk, usb string
	var headless bool
	var port uint16
	cmd := &cobra.Command{
		Use:   "qemu-pc CODE VARS",
		Short: "Probe PC boot media with Q35, UEFI and NVMe",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, inputs []string) error {
			fastboot := cmd.Flags().Changed("fastboot")
			args, err := pcArgs(inputs, disk, usb, headless, fastboot)
			if err != nil {
				return fmt.Errorf("configure PC: %w", err)
			}
			if fastboot {
				err = runFastboot(cmd.Context(), args, port)
			} else {
				err = foreground(cmd.Context(), args)
			}
			if err != nil {
				return fmt.Errorf("boot PC: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&disk, "disk", "", "Absolute path to a raw NVMe image (default blank 64 GiB)")
	cmd.Flags().StringVar(&usb, "usb", "", "Absolute path to a read-only raw USB boot image")
	cmd.Flags().BoolVar(&headless, "headless", false, "Use only the serial console")
	cmd.Flags().Uint16Var(&port, "fastboot", 0, "Enter GBL Fastboot and serve TCP on 127.0.0.1 (0 selects a free port)")
	cmd.Flags().Lookup("fastboot").NoOptDefVal = "5554"
	return cmd
}

// pcAndroidCommand boots the packaged NVMe image with the Cuttlefish guest devices.
func pcAndroidCommand() *cobra.Command {
	var headless bool
	cmd := &cobra.Command{
		Use:   "qemu-pc-android CODE VARS DISK RUTABAGA",
		Short: "Boot the single GrapheneBook disk on a Q35 PC",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, inputs []string) error {
			if err := runQEMU(cmd.Context(), pcAndroidArgs(inputs, headless), filepath.Dir(inputs[3])); err != nil {
				return fmt.Errorf("boot GrapheneBook PC: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&headless, "headless", false, "Use only the serial console")
	return cmd
}

func pcAndroidArgs(inputs []string, headless bool) []string {
	args := pcFirmwareArgs(inputs, "file="+qemuPath(inputs[2]), headless, false)
	// NVMe discovery uses the boot partition UUID. Let Q35 assign PCI slots.
	return androidDevices(args, "", "")
}

// pcArgs prioritizes USB over NVMe and leaves media-free boots to the UEFI shell.
func pcArgs(inputs []string, disk, usb string, headless, fastboot bool) ([]string, error) {
	if fastboot && disk == "" && usb == "" {
		return nil, errors.New("--fastboot requires --disk or --usb with Android boot media")
	}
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
	args := pcFirmwareArgs(inputs, source, headless, fastboot)
	args = append(args, "-device", "VGA")
	if usb != "" {
		args = append(args,
			"-drive", "if=none,id=usb,format=raw,readonly=on,file="+qemuPath(usb),
			"-device", "usb-storage,bus=xhci.0,drive=usb,bootindex=1",
		)
	}
	return args, nil
}

// pcFirmwareArgs keeps the OVMF variable store and NVMe writes disposable.
func pcFirmwareArgs(inputs []string, source string, headless, fastboot bool) []string {
	args := qemuBaseArgs("q35,accel=kvm", headless)
	if fastboot {
		// OVMF connects the NIC driver for boot devices. Keep USB and NVMe first.
		args = append(args,
			"-netdev", "tap,id=gbfb,ifname=gbfb,script=no,downscript=no",
			"-device", "e1000e,netdev=gbfb,bootindex=3",
		)
	}
	args = append(args,
		"-drive", "if=pflash,unit=0,format=raw,readonly=on,file="+qemuPath(inputs[0]),
		"-drive", "if=pflash,unit=1,format=raw,snapshot=on,file="+qemuPath(inputs[1]),
		"-drive", "if=none,id=os,format=raw,snapshot=on,"+source,
		"-device", "nvme,drive=os,serial=graphenebook,bootindex=2",
		"-device", "qemu-xhci,id=xhci",
		"-device", "usb-kbd,bus=xhci.0",
		"-device", "usb-tablet,bus=xhci.0",
	)
	if !fastboot {
		args = append(args, "-nic", "user,model=e1000e,restrict=on")
	}
	return args
}
