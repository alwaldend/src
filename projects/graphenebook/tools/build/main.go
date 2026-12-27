package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// main dispatches the image actions declared by GrapheneBook's Bazel targets.
func main() {
	cmd := &cobra.Command{Use: "build", SilenceUsage: true}
	cmd.AddCommand(&cobra.Command{
		Use:   "esp OUTPUT MTOOLS BOOTLOADER METADATA",
		Short: "Build the x86-64 EFI System Partition",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := buildESP(cmd.Context(), args[0], args[1], args[2], args[3]); err != nil {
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
			if err := serialBoot(cmd.Context(), args[0], args[1], args[2], args[3]); err != nil {
				return fmt.Errorf("build serial boot image %q: %w", args[0], err)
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
