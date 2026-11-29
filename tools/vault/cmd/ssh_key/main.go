package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"git.alwaldend.com/alwaldend/src/tools/go/pkg/sensitiveerr"
	vault "github.com/hashicorp/vault/api"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

// validRecord verifies the complete cached Ed25519 pair without exposing it.
func validRecord(data map[string]any) error {
	private, _ := data["private_key"].(string)
	public, _ := data["public_key"].(string)
	fingerprint, _ := data["fingerprint"].(string)
	if data["algorithm"] != "ssh-ed25519" {
		return errors.New("cached SSH algorithm is invalid")
	}
	parsed, err := ssh.ParseRawPrivateKey([]byte(private))
	if err != nil {
		return sensitiveerr.WithContext("parse cached private key", err)
	}
	key, ok := parsed.(*ed25519.PrivateKey)
	if !ok {
		return errors.New("cached private key is not Ed25519")
	}
	if !bytes.Equal(*key, ed25519.NewKeyFromSeed(key.Seed())) {
		return errors.New("cached private key is internally inconsistent")
	}
	derived, err := ssh.NewPublicKey(key.Public())
	if err != nil {
		return sensitiveerr.WithContext("derive cached public key", err)
	}
	if public != string(ssh.MarshalAuthorizedKey(derived)) || fingerprint != ssh.FingerprintSHA256(derived) {
		return errors.New("cached SSH pair or fingerprint does not match")
	}
	return nil
}

// ensure reuses an intact SSH key record or creates a new pair exactly once.
func ensure(ctx context.Context, publishOnly bool) (bool, error) {
	mount, path := os.Getenv("VAULT_SSH_KEY_MOUNT"), os.Getenv("VAULT_SSH_KEY_PATH")
	pattern := regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*(/[A-Za-z0-9_-][A-Za-z0-9_.-]*)*$`)
	if !pattern.MatchString(mount) || strings.Contains(mount, "/") || !pattern.MatchString(path) {
		return false, errors.New("set a valid VAULT_SSH_KEY_MOUNT and VAULT_SSH_KEY_PATH")
	}
	address, err := url.Parse(os.Getenv("VAULT_ADDR"))
	if err != nil {
		return false, sensitiveerr.WithContext("parse VAULT_ADDR", err)
	}
	if address.Scheme != "https" || address.Host == "" || address.User != nil || address.RawQuery != "" || address.Fragment != "" {
		return false, errors.New("VAULT_ADDR must be an HTTPS URL")
	}
	if token := os.Getenv("VAULT_TOKEN"); token == "" || strings.ContainsAny(token, "\r\n") {
		return false, errors.New("missing or invalid VAULT_TOKEN")
	}
	if skip := os.Getenv("VAULT_SKIP_VERIFY"); skip != "" && skip != "false" && skip != "0" {
		return false, errors.New("Vault TLS verification must be enabled")
	}
	configuration := vault.DefaultConfig()
	configuration.DisableRedirects = true
	configuration.HttpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return errors.New("Vault redirect rejected") }
	client, err := vault.NewClient(configuration)
	if err != nil {
		return false, sensitiveerr.WithContext("configure Vault", err)
	}
	client.SetMaxRetries(0)
	kv := client.KVv2(mount)
	stored, err := kv.Get(ctx, path)
	if err == nil {
		if err := validRecord(stored.Data); err != nil {
			return false, fmt.Errorf("validate cached SSH identity: %w", err)
		}
		if publishOnly {
			if err := publishPublic(ctx, kv, path+"_public", stored.Data); err != nil {
				return false, fmt.Errorf("publish cached SSH public key: %w", err)
			}
		}
		return true, nil
	}
	if !errors.Is(err, vault.ErrSecretNotFound) {
		return false, sensitiveerr.WithContext("read SSH key cache", err)
	}
	if publishOnly {
		return false, errors.New("the original SSH key record must exist before public-key publication")
	}
	metadata, err := client.Logical().ReadWithContext(ctx, mount+"/metadata/"+path)
	if err != nil {
		return false, sensitiveerr.WithContext("check SSH key history", err)
	}
	if stored != nil || metadata != nil {
		return false, errors.New("SSH key history exists without usable data; restore the original identity")
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return false, fmt.Errorf("generate SSH key pair: %w", err)
	}
	encoded, err := ssh.MarshalPrivateKey(private, "Vault-managed Ed25519 key")
	if err != nil {
		return false, sensitiveerr.WithContext("encode SSH private key", err)
	}
	publicKey, err := ssh.NewPublicKey(public)
	if err != nil {
		return false, sensitiveerr.WithContext("encode SSH public key", err)
	}
	data := map[string]any{"algorithm": "ssh-ed25519", "private_key": string(pem.EncodeToMemory(encoded)), "public_key": string(ssh.MarshalAuthorizedKey(publicKey)), "fingerprint": ssh.FingerprintSHA256(publicKey)}
	if _, err := kv.Put(ctx, path, data, vault.WithCheckAndSet(0)); err != nil {
		return false, sensitiveerr.WithContext("store SSH key pair with CAS=0", err)
	}
	return false, nil
}

// publishPublic creates a public-only sibling or accepts an exact existing copy.
func publishPublic(ctx context.Context, kv *vault.KVv2, path string, pair map[string]any) error {
	data := map[string]any{"public_key": pair["public_key"], "fingerprint": pair["fingerprint"]}
	stored, err := kv.Get(ctx, path)
	if err == nil {
		public, _ := stored.Data["public_key"].(string)
		fingerprint, _ := stored.Data["fingerprint"].(string)
		if len(stored.Data) != len(data) || public != data["public_key"] ||
			fingerprint != data["fingerprint"] {
			return errors.New("existing SSH public record does not match the cached identity")
		}
		return nil
	}
	if !errors.Is(err, vault.ErrSecretNotFound) {
		return sensitiveerr.WithContext("read SSH public record", err)
	}
	if _, err := kv.Put(ctx, path, data, vault.WithCheckAndSet(0)); err != nil {
		return sensitiveerr.WithContext("store SSH public record with CAS=0", err)
	}
	return nil
}

// command supplies a bounded, cancellation-aware IaC bootstrap entry point.
func command() *cobra.Command {
	root := &cobra.Command{Use: "ssh_key", Short: "Create or reuse an Ed25519 SSH key pair in Vault", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(&cobra.Command{Use: "ensure", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		ctx, cancel := context.WithTimeout(cmd.Context(), time.Minute)
		defer cancel()
		cached, err := ensure(ctx, false)
		if err != nil {
			return fmt.Errorf("ensure SSH key pair: %w", err)
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "SSH key pair stored in Vault (cached=%t).\n", cached); err != nil {
			return fmt.Errorf("write completion: %w", err)
		}
		return nil
	}})
	root.AddCommand(&cobra.Command{Use: "publish", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		ctx, cancel := context.WithTimeout(cmd.Context(), time.Minute)
		defer cancel()
		if _, err := ensure(ctx, true); err != nil {
			return fmt.Errorf("publish SSH public key: %w", err)
		}
		return nil
	}})
	return root
}

// main reports sanitized failures and propagates cancellation.
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if err := command().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
