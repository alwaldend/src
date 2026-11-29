package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// main runs the initializer with the Vault executable and key location selected by Bazel.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var options keyOptions
	command := &cobra.Command{
		Use:           "initialize_key",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := initialize(cmd.Context(), options); err != nil {
				return fmt.Errorf("initialize repository signing key: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Initialized the F-Droid repository signing key in Vault.")
			return nil
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.keytool, "keytool", "", "pinned JDK Keytool executable")
	flags.StringVar(&options.vault, "vault", "", "pinned Vault executable")
	flags.StringVar(&options.mount, "vault-mount", "", "Vault KV v2 mount")
	flags.StringVar(&options.path, "secret-path", "", "path within the Vault mount")
	flags.StringVar(&options.alias, "key-alias", "", "repository signing key alias")
	flags.StringVar(&options.subject, "certificate-subject", "", "distinguished name for the signing certificate")
	for _, name := range []string{"keytool", "vault", "vault-mount", "secret-path", "key-alias", "certificate-subject"} {
		if err := command.MarkFlagRequired(name); err != nil {
			fmt.Fprintf(os.Stderr, "require --%s: %v\n", name, err)
			os.Exit(1)
		}
	}
	err := command.ExecuteContext(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// keyOptions identifies the tools, secret destination, and certificate to create.
type keyOptions struct {
	// keytool is the pinned JDK executable.
	keytool string
	// vault is the pinned Vault executable.
	vault string
	// mount names the Vault KV v2 mount.
	mount string
	// path identifies the secret under the mount.
	path string
	// alias identifies the key within the keystore.
	alias string
	// subject is the certificate's distinguished name.
	subject string
}

// initialize generates a fresh key and stores it only if the Vault entry has no version.
func initialize(ctx context.Context, options keyOptions) (resultErr error) {
	directory, err := os.MkdirTemp("", "fdroid-signing-")
	if err != nil {
		return fmt.Errorf("create private keystore directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(directory); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("remove private keystore directory: %w", err))
		}
	}()

	keystore := filepath.Join(directory, "repository.p12")
	var randomPassword [32]byte
	if _, err := rand.Read(randomPassword[:]); err != nil {
		return fmt.Errorf("generate keystore password: %w", err)
	}
	password := base64.RawURLEncoding.EncodeToString(randomPassword[:])

	generate := exec.CommandContext(ctx, options.keytool,
		"-genkeypair", "-noprompt", "-storetype", "PKCS12",
		"-keystore", keystore, "-storepass:env", "FDROID_INITIAL_KEY_PASSWORD",
		"-alias", options.alias, "-dname", options.subject,
		"-keyalg", "RSA", "-keysize", "4096", "-validity", "9125",
	)
	keytoolEnv := slices.DeleteFunc(os.Environ(), func(variable string) bool {
		return strings.HasPrefix(variable, "VAULT_TOKEN=")
	})
	generate.Env = append(keytoolEnv, "FDROID_INITIAL_KEY_PASSWORD="+password)
	generate.Stderr = os.Stderr
	if err := generate.Run(); err != nil {
		return fmt.Errorf("generate repository key with %q: %w", options.keytool, err)
	}
	key, err := os.ReadFile(keystore)
	if err != nil {
		return fmt.Errorf("read generated keystore: %w", err)
	}
	payload, err := json.Marshal(map[string]string{
		"keystore_base64": base64.StdEncoding.EncodeToString(key),
		"password":        password,
	})
	if err != nil {
		return fmt.Errorf("encode repository key for Vault: %w", err)
	}

	write := exec.CommandContext(ctx, options.vault, "kv", "put", "-cas=0", "-mount="+options.mount, options.path, "-")
	write.Stdin = bytes.NewReader(payload)
	write.Stderr = os.Stderr
	if err := write.Run(); err != nil {
		return fmt.Errorf("create signing key at Vault path %q: %w", options.path, err)
	}
	return nil
}
