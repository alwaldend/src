package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// main dispatches the image actions declared by GrapheneBook's Bazel targets.
func main() {
	cmd := &cobra.Command{Use: "build", SilenceUsage: true}
	var dtb string
	kernel := &cobra.Command{
		Use:   "kernel OUTPUT SOURCE CLANG TOOLS OPENSSL CONFIG...",
		Short: "Compile the GrapheneOS ARM64 kernel",
		Args:  cobra.MinimumNArgs(6),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := buildKernel(cmd.Context(), args[0], args[1], args[2], args[3], args[4], dtb, args[5:]); err != nil {
				return fmt.Errorf("build kernel %q: %w", args[0], err)
			}
			return nil
		},
	}
	kernel.Flags().StringVar(&dtb, "dtb", "", "Build the Qualcomm device tree named by the output file")
	cmd.AddCommand(kernel)
	cmd.AddCommand(&cobra.Command{
		Use:   "ramdisk OUTPUT BOARD_CPIO ANDROID_RAMDISK BOOTCONFIG",
		Short: "Combine the board files, Android ramdisk and Linux boot configuration",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := androidRamdisk(args[0], args[1], args[2], args[3]); err != nil {
				return fmt.Errorf("build Android ramdisk %q: %w", args[0], err)
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "usb OUTPUT MTOOLS KERNEL DTB INITRD",
		Short: "Build the Zenbook EFI USB disk",
		Args:  cobra.ExactArgs(5),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := buildUSB(cmd.Context(), args[0], args[1], args[2], args[3], args[4]); err != nil {
				return fmt.Errorf("build USB image %q: %w", args[0], err)
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "esp OUTPUT MTOOLS BOOTLOADER METADATA [ENTRY]",
		Short: "Build the x86-64 EFI System Partition",
		Args:  cobra.RangeArgs(4, 5),
		RunE: func(cmd *cobra.Command, args []string) error {
			var entry string
			if len(args) == 5 {
				entry = args[4]
			}
			if err := buildESP(cmd.Context(), args[0], args[1], args[2], args[3], entry); err != nil {
				return fmt.Errorf("build ESP %q: %w", args[0], err)
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "disk OUTPUT SIMG2IMG ESP DESKTOP_FILES...",
		Short: "Assemble the desktop images into a raw GPT disk",
		Args:  cobra.MinimumNArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := assemble(cmd.Context(), args[0], args[1], args[2], args[3:]); err != nil {
				return fmt.Errorf("build disk %q: %w", args[0], err)
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "serial OUTPUT AVBTOOL KEY BOOT",
		Short: "Enable early serial logging in a signed copy of the desktop boot image",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configuredBoot(cmd.Context(), args[0], args[1], args[2], args[3], serialConsole); err != nil {
				return fmt.Errorf("build serial boot image %q: %w", args[0], err)
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "pcboot OUTPUT AVBTOOL KEY BOOT BOOTCONFIG PARTITION",
		Short: "Sign a PC boot slot with its GPT identity and desktop settings",
		Args:  cobra.ExactArgs(6),
		RunE: func(cmd *cobra.Command, args []string) error {
			settings, err := os.ReadFile(args[4])
			if err != nil {
				return fmt.Errorf("read bootconfig %q: %w", args[4], err)
			}
			line, err := pcCommandLine(args[5], string(settings))
			if err != nil {
				return fmt.Errorf("configure %s: %w", args[5], err)
			}
			if err := configuredBoot(cmd.Context(), args[0], args[1], args[2], args[3], line); err != nil {
				return fmt.Errorf("build PC boot image %q: %w", args[0], err)
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "persistent OUTPUT AVBTOOL KEY PUBKEY BOOTCONFIG OS_SLOT STATE_SLOT",
		Short: "Sign and assemble the Cuttlefish instance disk",
		Args:  cobra.ExactArgs(7),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := persistentDisk(cmd.Context(), args[0], args[1], args[2], args[3], args[4], args[5], args[6]); err != nil {
				return fmt.Errorf("build companion disk %q: %w", args[0], err)
			}
			return nil
		},
	})
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
