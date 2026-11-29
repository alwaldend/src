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

// executeAPKSigning signs one APK through the selected app's Vault Transit endpoint.
func executeAPKSigning(ctx context.Context, args []string) error {
	var java, signerJAR, vault, transitPath, input, output string
	command := &cobra.Command{
		Use: "sign-apk", Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			certificate := os.Getenv("ANDROID_APK_CERTIFICATE")
			if certificate == "" {
				return errors.New("the app signing certificate was not injected")
			}
			base := os.Getenv("BUILD_WORKING_DIRECTORY")
			signer := exec.CommandContext(cmd.Context(), java, "-jar", signerJAR, certificate,
				transitPath, callerPath(base, input), callerPath(base, output))
			signer.Env = append(os.Environ(), "ANDROID_APK_VAULT_COMMAND="+vault)
			signer.Stdout = cmd.OutOrStdout()
			signer.Stderr = cmd.ErrOrStderr()
			if err := signer.Run(); err != nil {
				return fmt.Errorf("sign release APK %q: %w", input, err)
			}
			return nil
		},
	}
	flags := command.Flags()
	flags.StringVar(&java, "java", "", "packaged JVM for APK signing")
	flags.StringVar(&signerJAR, "signer", "", "packaged APK signer JAR")
	flags.StringVar(&vault, "vault", "", "packaged Vault command")
	flags.StringVar(&transitPath, "transit-path", "", "Vault Transit signing endpoint")
	flags.StringVar(&input, "input", "", "unsigned APK")
	flags.StringVar(&output, "output", "", "signed APK output")
	for _, name := range []string{"java", "signer", "vault", "transit-path", "input", "output"} {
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
