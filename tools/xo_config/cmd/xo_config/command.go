package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"
)

// newCommand builds the CLI with separate handlers for each XO operation.
func newCommand() *cobra.Command {
	root := &cobra.Command{
		Use:          "xo_config",
		Short:        "Configure Xen Orchestra and inspect its inventory",
		Args:         cobra.ExactArgs(0),
		SilenceUsage: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			return errors.New("a subcommand is required. Run xo_config --help")
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetFlagErrorFunc(func(cmd *cobra.Command, _ error) error {
		return fmt.Errorf("invalid flags. Run %s --help", cmd.CommandPath())
	})
	root.AddCommand(
		connectedCommand("inspect", "Inspect XO inventory", inspect),
		connectedCommand("apply-oidc", "Configure the XO OIDC plugin", func(r *rpc, out io.Writer) error {
			if err := applyOIDC(r, os.Getenv("XO_OIDC_CONFIGURATION"), out); err != nil {
				return fmt.Errorf("apply OIDC configuration: %w", err)
			}
			return nil
		}),
		connectedCommand("register-host", "Register an XCP-ng host", registerHostEnv),
		connectedCommand("ensure-cache-storage", "Ensure the runner cache SMB repository exists", ensureCacheStorageFromEnv),
		connectedCommand("ensure-smb-storage", "Ensure the AppRole SMB repository exists", ensureSmbStorageFromEnv),
		externalCommand("oidc-identities", "Find synchronized OIDC identities for Terraform", externalOIDCIdentities),
		externalCommand("find-smb-storage", "Find an existing SMB repository for Terraform", externalSmbStorage),
		sessionCommand("find-boot-vhd", "Find a published boot VHD for Terraform", cobra.ExactArgs(0),
			func(cmd *cobra.Command, r *rpc, _ []string) error {
				if err := readPublishedVHD(r, cmd.InOrStdin(), cmd.OutOrStdout()); err != nil {
					return fmt.Errorf("read published VHD: %w", err)
				}
				return nil
			}),
		lockedDiskCommand("ensure-image-vm", "Reconcile the VM for a published boot image", cobra.ExactArgs(0),
			func(r *rpc, out io.Writer, _ []string, upload func(string, *os.File) (string, error)) error {
				if err := ensureImageVM(r, os.Getenv("XO_VM_BOOT_SHA256"), os.Getenv("XO_VM_BOOT_VDI"), out, upload); err != nil {
					return fmt.Errorf("reconcile image VM: %w", err)
				}
				return nil
			}),
		lockedDiskCommand("publish-vhd IMAGE SHA256", "Publish a verified boot VHD to XO", cobra.ExactArgs(2),
			func(r *rpc, out io.Writer, args []string, upload func(string, *os.File) (string, error)) error {
				if err := publishVMImage(r, args[0], args[1], out, upload); err != nil {
					return fmt.Errorf("publish boot image: %w", err)
				}
				return nil
			}),
		convertVHDCommand(),
		importTemplateCommand(),
	)
	return root
}

// connectedCommand runs an operation using the XO connection from the environment.
func connectedCommand(name, short string, operation func(*rpc, io.Writer) error) *cobra.Command {
	return sessionCommand(name, short, cobra.ExactArgs(0), func(cmd *cobra.Command, r *rpc, _ []string) error {
		if err := operation(r, cmd.OutOrStdout()); err != nil {
			return fmt.Errorf("run XO operation: %w", err)
		}
		return nil
	})
}

// sessionCommand opens an XO session after Cobra validates the arguments.
func sessionCommand(use, short string, args cobra.PositionalArgs, operation func(*cobra.Command, *rpc, []string) error) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  args,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := withXO(cmd.Context(), func(r *rpc) error {
				if err := operation(cmd, r, args); err != nil {
					return fmt.Errorf("execute %s: %w", cmd.Name(), err)
				}
				return nil
			}); err != nil {
				return fmt.Errorf("%s: %w", cmd.Name(), err)
			}
			return nil
		},
	}
}

// lockedDiskCommand serializes a VM operation and gives it the verified disk uploader.
func lockedDiskCommand(use, short string, args cobra.PositionalArgs, operation func(*rpc, io.Writer, []string, func(string, *os.File) (string, error)) error) *cobra.Command {
	return sessionCommand(use, short, args, func(cmd *cobra.Command, r *rpc, args []string) error {
		if err := withVMOperationLock(cmd.Name(), func() error {
			if err := withDiskUpload(cmd.Context(), func(upload func(string, *os.File) (string, error)) error {
				if err := operation(r, cmd.OutOrStdout(), args, upload); err != nil {
					return fmt.Errorf("reconcile XO disk: %w", err)
				}
				return nil
			}); err != nil {
				return fmt.Errorf("run locked disk operation: %w", err)
			}
			return nil
		}); err != nil {
			return fmt.Errorf("serialize VM operation: %w", err)
		}
		return nil
	})
}

// convertVHDCommand converts a local raw disk without opening an XO session.
func convertVHDCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "convert-vhd RAW OUTPUT.vhd",
		Short: "Convert a local raw disk to a verified VHD",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
			defer cancel()
			if err := convertRawVHD(ctx, args[0], args[1], cmd.OutOrStdout()); err != nil {
				return fmt.Errorf("convert raw disk: %w", err)
			}
			return nil
		},
	}
}

// externalCommand connects a Terraform external operation to the command streams.
func externalCommand(name, short string, operation func(context.Context, io.Reader, io.Writer) error) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: short,
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := operation(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout()); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			return nil
		},
	}
}

// withXO opens and closes an authenticated session around a single CLI operation.
func withXO(ctx context.Context, operation func(*rpc) error) error {
	r, err := connect(ctx, os.Getenv("XOA_URL"), os.Getenv("XOA_TOKEN"), os.Getenv("XOA_INSECURE") == "true")
	if err != nil {
		return fmt.Errorf("open XO session: %w", err)
	}
	defer r.conn.Close()
	if err := operation(r); err != nil {
		return fmt.Errorf("run XO operation: %w", err)
	}
	return nil
}

// importTemplateCommand selects an image and prepares it before opening a session.
func importTemplateCommand() *cobra.Command {
	var defaultVHD bool
	cmd := &cobra.Command{
		Use:   "import-template [image-path]",
		Short: "Import a VM template (defaults to the XO_TEMPLATE_IMAGE path)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			imagePath := os.Getenv("XO_TEMPLATE_IMAGE")
			if len(args) == 1 {
				imagePath = args[0]
			}
			options := templateOptionsFromEnv(imagePath)
			if defaultVHD && options.Format == "" {
				options.Format = "vhd"
			}
			inputFormat, err := templateConversionInput(options.Image, options.Format)
			if err != nil {
				return fmt.Errorf("select template disk format: %w", err)
			}
			if inputFormat != "" {
				ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
				defer cancel()
				cleanup, err := prepareTemplateDisk(ctx, &options, inputFormat)
				if err != nil {
					return fmt.Errorf("prepare template disk: %w", err)
				}
				defer cleanup()
			}
			if err := withXO(cmd.Context(), func(r *rpc) error {
				if err := importTemplateWithUpload(cmd.Context(), r, options, cmd.OutOrStdout()); err != nil {
					return fmt.Errorf("upload and configure template: %w", err)
				}
				return nil
			}); err != nil {
				return fmt.Errorf("import template: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&defaultVHD, "vhd", false, "Default to VHD when XO_TEMPLATE_FORMAT is unset")
	return cmd
}
