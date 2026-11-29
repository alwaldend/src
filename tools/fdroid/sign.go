package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// signingOptions identifies the repository inputs and the destination for one release.
type signingOptions struct {
	// config is the packaged F-Droid configuration.
	config string
	// icon is the generated repository icon.
	icon string
	// metadata lists the project-owned metadata files to stage.
	metadata []string
	// apkDirectory contains the publisher's signed APKs.
	apkDirectory string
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
	flags.StringVar(&options.apkDirectory, "apk-directory", "", "directory of signed release APKs")
	flags.StringVar(&options.outputDirectory, "output-directory", "", "new release output directory")
	for _, name := range []string{"config", "icon", "apk-directory", "output-directory"} {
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
	apkDirectory := callerPath(base, options.apkDirectory)
	output := callerPath(base, options.outputDirectory)
	if _, err := os.Lstat(output); err == nil {
		return fmt.Errorf("output directory %q already exists", output)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect output directory %q: %w", output, err)
	}
	entries, err := os.ReadDir(apkDirectory)
	if err != nil {
		return fmt.Errorf("read APK directory %q: %w", apkDirectory, err)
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
	if _, err := copyFile(options.config, filepath.Join(staging, "config.yml"), 0o600); err != nil {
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

	expected := make(map[string]int)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".apk") {
			continue
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("APK input %q must be a regular file", entry.Name())
		}
		digest, err := copyFile(filepath.Join(apkDirectory, entry.Name()), filepath.Join(repo, entry.Name()), 0o644)
		if err != nil {
			return fmt.Errorf("stage release APK: %w", err)
		}
		expected[digest]++
	}
	if len(expected) == 0 {
		return fmt.Errorf("APK directory %q contains no APKs", apkDirectory)
	}
	if err := run(ctx, staging, []string{"update", "--pretty", "--rename-apks"}); err != nil {
		return fmt.Errorf("sign repository: %w", err)
	}
	if err := verifyRepository(repo, expected); err != nil {
		return fmt.Errorf("verify signed repository: %w", err)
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

// verifyRepository detects when F-Droid silently leaves a staged APK out of the signed index.
func verifyRepository(repo string, expected map[string]int) error {
	entry, err := os.Stat(filepath.Join(repo, "entry.jar"))
	if err != nil {
		return fmt.Errorf("inspect signed entry.jar: %w", err)
	}
	if entry.Size() == 0 {
		return errors.New("signed entry.jar is empty")
	}
	data, err := os.ReadFile(filepath.Join(repo, "index-v2.json"))
	if err != nil {
		return fmt.Errorf("read generated index: %w", err)
	}
	var index struct {
		Packages map[string]struct {
			Versions map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &index); err != nil {
		return fmt.Errorf("decode generated index: %w", err)
	}
	for _, app := range index.Packages {
		for digest := range app.Versions {
			expected[digest]--
		}
	}
	for digest, remaining := range expected {
		if remaining != 0 {
			return fmt.Errorf("index does not match supplied APKs for SHA-256 %s", digest)
		}
	}
	return nil
}
