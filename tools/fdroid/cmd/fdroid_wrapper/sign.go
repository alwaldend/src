package main

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"
)

// signingOptions identifies the repository inputs and the destination for one release.
type signingOptions struct {
	// config is the packaged F-Droid configuration.
	config string
	// icon is the generated repository icon.
	icon string
	// metadata lists the project-owned metadata files to stage.
	metadata []string
	// redeploy identifies locally signed APKs by package name.
	redeploy []string
	// previousRepo overrides the configured repository URL when fetching the deployed index.
	previousRepo string
	// noPreviousRepo builds using local APKs only.
	noPreviousRepo bool
	// java is the packaged JVM for repository index signing.
	java string
	// indexSigner is the executable JAR for signing and verification.
	indexSigner string
	// vault is the Vault command used by the remote signer.
	vault string
	// transitPath names the repository key's Transit signing endpoint.
	transitPath string
	// outputDirectory is the new directory that will contain the public repo.
	outputDirectory string
}

// executeSigning parses options for the wrapper's repository signing command.
func executeSigning(ctx context.Context, args []string) error {
	var options signingOptions
	command := &cobra.Command{
		Use: "sign-repository", Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return signRepository(cmd.Context(), options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.config, "config", "", "repository configuration file")
	flags.StringVar(&options.icon, "icon", "", "generated repository PNG")
	flags.StringArrayVar(&options.metadata, "metadata", nil, "app metadata file (repeatable)")
	flags.StringArrayVar(&options.redeploy, "redeploy", nil, "signed local APK as PACKAGE=PATH (repeatable)")
	flags.StringVar(&options.previousRepo, "previous-repo", "", "override the deployed repository HTTPS URL (defaults to repo_url)")
	flags.BoolVar(&options.noPreviousRepo, "no-previous-repo", false, "use local APKs without fetching the deployed repository")
	command.MarkFlagsMutuallyExclusive("previous-repo", "no-previous-repo")
	flags.StringVar(&options.java, "java", "", "packaged JVM for index signing")
	flags.StringVar(&options.indexSigner, "index-signer", "", "packaged repository index signer JAR")
	flags.StringVar(&options.vault, "vault", "", "packaged Vault command")
	flags.StringVar(&options.transitPath, "transit-path", "", "Vault Transit signing endpoint")
	flags.StringVar(&options.outputDirectory, "output-directory", "", "new release output directory")
	for _, name := range []string{"config", "icon", "java", "index-signer", "vault", "transit-path", "output-directory"} {
		if err := command.MarkFlagRequired(name); err != nil {
			return fmt.Errorf("require --%s: %w", name, err)
		}
	}
	command.SetArgs(args)
	if err := command.ExecuteContext(ctx); err != nil {
		return fmt.Errorf("run signing command: %w", err)
	}
	return nil
}

// signRepository prepares a private workspace and publishes its signed repo into a new directory.
func signRepository(ctx context.Context, options signingOptions) (resultErr error) {
	base := os.Getenv("BUILD_WORKING_DIRECTORY")
	output := callerPath(base, options.outputDirectory)
	if _, err := os.Lstat(output); err == nil {
		return fmt.Errorf("output directory %q already exists", output)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect output directory %q: %w", output, err)
	}
	apps, err := selectApps(base, options.metadata, options.redeploy)
	if err != nil {
		return fmt.Errorf("select repository apps: %w", err)
	}
	previousURL, err := options.previousURL()
	if err != nil {
		return fmt.Errorf("resolve deployed repository: %w", err)
	}
	certificate := os.Getenv("FDROID_REPO_CERTIFICATE")
	if certificate == "" {
		return errors.New("FDROID_REPO_CERTIFICATE must name the repository's public certificate")
	}

	parent := filepath.Dir(output)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create output parent %q: %w", parent, err)
	}
	staging, err := os.MkdirTemp(parent, ".fdroid-")
	if err != nil {
		return fmt.Errorf("create private staging directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(staging); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("remove staging directory %q: %w", staging, err))
		}
	}()

	repo := filepath.Join(staging, "repo")
	metadata := filepath.Join(staging, "metadata")
	for _, directory := range []string{repo, metadata} {
		if err := os.Mkdir(directory, 0o755); err != nil {
			return fmt.Errorf("create staging subdirectory %q: %w", directory, err)
		}
	}
	if err := stageRepositoryConfig(options.config, certificate, filepath.Join(staging, "config.yml")); err != nil {
		return fmt.Errorf("stage repository configuration: %w", err)
	}
	if _, err := copyFile(options.icon, filepath.Join(staging, "icon.png"), 0o644); err != nil {
		return fmt.Errorf("stage repository icon: %w", err)
	}
	for _, source := range options.metadata {
		if _, err := copyFile(source, filepath.Join(metadata, filepath.Base(source)), 0o644); err != nil {
			return fmt.Errorf("stage app metadata: %w", err)
		}
	}

	var previous *publishedIndex
	if previousURL != "" {
		previous, err = fetchPublishedIndex(ctx, staging, previousURL, options.java, options.indexSigner, certificate)
		if err != nil {
			return fmt.Errorf("load deployed repository: %w", err)
		}
		fmt.Printf("Previous index SHA-256 %s\n", previous.digest)
	}
	expected, err := stageAPKs(ctx, repo, apps, previous)
	if err != nil {
		return fmt.Errorf("stage repository APKs: %w", err)
	}
	if err := run(ctx, staging, []string{"update", "--nosign", "--pretty", "--rename-apks"}); err != nil {
		return fmt.Errorf("generate unsigned repository indexes: %w", err)
	}
	unchanged, err := verifyRepository(repo, expected, previous)
	if err != nil {
		return fmt.Errorf("verify generated repository index: %w", err)
	}
	if unchanged {
		fmt.Println("Repository releases and metadata are unchanged.")
		return nil
	}
	signer := exec.CommandContext(ctx, options.java, "-jar", options.indexSigner, "sign", certificate, options.vault, options.transitPath, repo)
	if output, err := signer.CombinedOutput(); err != nil {
		return fmt.Errorf("sign repository indexes with Vault Transit: %w: %s", err, strings.TrimSpace(string(output)))
	}

	if err := os.Mkdir(output, 0o755); err != nil {
		return fmt.Errorf("reserve output directory %q: %w", output, err)
	}
	if err := os.Rename(repo, filepath.Join(output, "repo")); err != nil {
		if cleanupErr := os.Remove(output); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove output reservation %q: %w", output, cleanupErr))
		}
		return fmt.Errorf("write signed repository to %q: %w", output, err)
	}
	fmt.Printf("Signed F-Droid repository: %s\n", filepath.Join(output, "repo"))
	return nil
}

// stageRepositoryConfig supplies the public certificate for unsigned F-Droid index generation.
func stageRepositoryConfig(source, certificate, destination string) error {
	content, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read repository configuration %q: %w", source, err)
	}
	var configuration map[string]any
	if err := yaml.Unmarshal(content, &configuration); err != nil {
		return fmt.Errorf("decode repository configuration %q: %w", source, err)
	}
	if configuration == nil {
		return errors.New("repository configuration is empty")
	}
	certificatePEM, err := os.ReadFile(certificate)
	if err != nil {
		return fmt.Errorf("read repository certificate %q: %w", certificate, err)
	}
	block, _ := pem.Decode(certificatePEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return errors.New("repository certificate must be a PEM certificate")
	}
	parsed, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse repository certificate: %w", err)
	}
	configuration["repo_pubkey"] = hex.EncodeToString(parsed.Raw)
	staged, err := yaml.Marshal(configuration)
	if err != nil {
		return fmt.Errorf("encode unsigned repository configuration: %w", err)
	}
	if err := os.WriteFile(destination, staged, 0o600); err != nil {
		return fmt.Errorf("write unsigned repository configuration %q: %w", destination, err)
	}
	return nil
}

// previousURL reads F-Droid's repo_url when the caller uses the default deployment source.
func (options signingOptions) previousURL() (string, error) {
	if options.noPreviousRepo {
		return "", nil
	}
	if options.previousRepo != "" {
		return options.previousRepo, nil
	}
	data, err := os.ReadFile(options.config)
	if err != nil {
		return "", fmt.Errorf("read repository configuration %q: %w", options.config, err)
	}
	var configuration struct {
		RepoURL string `json:"repo_url"`
	}
	if err := yaml.Unmarshal(data, &configuration); err != nil {
		return "", fmt.Errorf("decode repository configuration %q: %w", options.config, err)
	}
	if configuration.RepoURL == "" {
		return "", fmt.Errorf("set repo_url in %q or pass --no-previous-repo for a local-only release", options.config)
	}
	return configuration.RepoURL, nil
}

// selectApps uses metadata filenames as the package inventory and associates local APKs by package.
func selectApps(base string, metadata, redeploy []string) (map[string]string, error) {
	apps := make(map[string]string, len(metadata))
	for _, path := range metadata {
		name, ok := strings.CutSuffix(filepath.Base(path), ".yml")
		if !ok || !validPackageName(name) {
			return nil, fmt.Errorf("invalid app metadata filename %q", path)
		}
		if _, exists := apps[name]; exists {
			return nil, fmt.Errorf("duplicate metadata for %q", name)
		}
		apps[name] = ""
	}
	for _, input := range redeploy {
		name, path, ok := strings.Cut(input, "=")
		if !ok || path == "" || filepath.Ext(path) != ".apk" {
			return nil, fmt.Errorf("expected PACKAGE=PATH to a signed APK, got %q", input)
		}
		existing, included := apps[name]
		if !included {
			return nil, fmt.Errorf("redeployed app %q is missing from the repository app targets", name)
		}
		if existing != "" {
			return nil, fmt.Errorf("duplicate local APK for %q", name)
		}
		apps[name] = callerPath(base, path)
	}
	return apps, nil
}

// validPackageName also guarantees that app names may be used as staged filenames.
func validPackageName(name string) bool {
	return name != "" && strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_.") == ""
}

// callerPath resolves publisher arguments against the Bazel invocation directory.
func callerPath(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

// copyFile copies an input into staging and returns the SHA-256 digest of its contents.
func copyFile(source, destination string, mode os.FileMode) (digest string, resultErr error) {
	input, err := os.Open(source)
	if err != nil {
		return "", fmt.Errorf("open input %q: %w", source, err)
	}
	defer func() {
		if err := input.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close input %q: %w", source, err))
		}
	}()
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return "", fmt.Errorf("create staged file %q: %w", destination, err)
	}
	defer func() {
		if err := output.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close staged file %q: %w", destination, err))
		}
	}()
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(output, hash), input); err != nil {
		return "", fmt.Errorf("copy input %q: %w", source, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
