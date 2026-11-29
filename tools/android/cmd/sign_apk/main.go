package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"
)

// main runs the signing command with cancellation support.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := executeAPKSigning(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// callerPath resolves publisher arguments against the Bazel invocation directory.
func callerPath(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

// executeAPKSigning signs one APK with the selected app's injected Vault key.
func executeAPKSigning(ctx context.Context, args []string) error {
	var apksigner, input, output string
	command := &cobra.Command{
		Use: "sign-apk", Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			keystore := os.Getenv("ANDROID_APK_KEYSTORE")
			if keystore == "" || os.Getenv("ANDROID_APK_KEY_PASSWORD") == "" {
				return errors.New("the app signing key was not injected")
			}
			base := os.Getenv("BUILD_WORKING_DIRECTORY")
			signer := exec.CommandContext(cmd.Context(), apksigner, "sign", "--ks", keystore,
				"--ks-pass", "env:ANDROID_APK_KEY_PASSWORD", "--ks-key-alias", "release",
				"--out", callerPath(base, output), callerPath(base, input))
			signer.Stdout = cmd.OutOrStdout()
			signer.Stderr = cmd.ErrOrStderr()
			if err := signer.Run(); err != nil {
				return fmt.Errorf("sign release APK %q: %w", input, err)
			}
			return nil
		},
	}
	flags := command.Flags()
	flags.StringVar(&apksigner, "apksigner", "", "packaged Android SDK signer")
	flags.StringVar(&input, "input", "", "unsigned APK")
	flags.StringVar(&output, "output", "", "signed APK output")
	for _, name := range []string{"apksigner", "input", "output"} {
		if err := command.MarkFlagRequired(name); err != nil {
			return fmt.Errorf("require --%s: %w", name, err)
		}
	}
	command.SetArgs(args)
	if err := command.ExecuteContext(ctx); err != nil {
		return fmt.Errorf("run APK signing command: %w", err)
	}
	return nil
}
