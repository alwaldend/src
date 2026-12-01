package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"git.alwaldend.com/alwaldend/src/tools/rules_binary_toolchain/pkg/config"
	"github.com/spf13/cobra"
)

// inputLimit bounds a config and its edited representation.
const inputLimit = 32 << 20

// options holds the file paths and named selection for one operation.
type options struct {
	// lock is the configuration path to read or edit.
	lock string
	// id names a toolchain in the configuration.
	id string
	// input is a single-toolchain bundle for put.
	input string
	// expected is an optional precondition obtained from inspect.
	expected string
}

// main runs the CLI with cancellable file replacement.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := command().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// command defines the public config operations and their flags.
func command() *cobra.Command {
	root := &cobra.Command{Use: "binary_toolchain", Short: "Manipulate Bazel binary toolchain configurations", SilenceUsage: true, SilenceErrors: true}
	jsonOutput := root.PersistentFlags().Bool("json", true, "Emit JSON (default and only format)")
	for _, spec := range []struct{ name, description string }{
		{"init", "Create an empty configuration"},
		{"inspect", "List toolchain identities, active versions, and selected archives"},
		{"validate", "Check the schema and toolchain/archive references"},
		{"get", "Extract a toolchain and all its archives"},
		{"put", "Insert or replace a named toolchain and all its archives"},
		{"remove", "Remove a named toolchain and all its archives"},
	} {
		opts := options{}
		sub := &cobra.Command{
			Use: spec.name, Short: spec.description, Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if !*jsonOutput {
					return errors.New("only JSON output is supported")
				}
				if cmd.Flags().Changed("expect-sha256") && opts.expected == "" {
					return errors.New("--expect-sha256 requires a SHA-256 digest")
				}
				result, err := opts.run(cmd.Context(), cmd.Name())
				if err != nil {
					return fmt.Errorf("%s %q: %w", cmd.Name(), opts.lock, err)
				}
				if _, err := cmd.OutOrStdout().Write(result); err != nil {
					return fmt.Errorf("write %s result: %w", cmd.Name(), err)
				}
				return nil
			},
		}
		sub.Flags().StringVar(&opts.lock, "lock", "", "Binary toolchain configuration file")
		if spec.name == "get" || spec.name == "put" || spec.name == "remove" {
			sub.Flags().StringVar(&opts.id, "toolchain", "", "Toolchain name in the config")
		}
		if spec.name == "put" {
			sub.Flags().StringVar(&opts.input, "input", "", "Single-toolchain configuration file, as produced by get")
		}
		if spec.name == "put" || spec.name == "remove" {
			sub.Flags().StringVar(&opts.expected, "expect-sha256", "", "Require this input file digest before changing the configuration")
		}
		root.AddCommand(sub)
	}
	return root
}

// resolvePath interprets relative paths from the workspace for bazel run.
func resolvePath(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(os.Getenv("BUILD_WORKSPACE_DIRECTORY"), path)
}

// readInput reads one bounded regular config file.
func readInput(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", path, err)
	}
	if !info.Mode().IsRegular() || info.Size() > inputLimit {
		return nil, fmt.Errorf("%q must be a regular file of at most %d bytes", path, inputLimit)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(f, inputLimit+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	if len(data) > inputLimit {
		return nil, fmt.Errorf("%q exceeds %d bytes", path, inputLimit)
	}
	return data, nil
}

// run reads a single snapshot, selects an operation and validates edited data before publication.
func (o options) run(ctx context.Context, operation string) ([]byte, error) {
	if o.lock == "" {
		return nil, errors.New("--lock is required")
	}
	path := resolvePath(o.lock)
	if operation == "init" {
		data, err := encodeLock(&lockDocument{Toolchains: []config.Toolchain{}, Archives: []config.Archive{}}, "    ")
		if err != nil {
			return nil, fmt.Errorf("encode empty config: %w", err)
		}
		if err := createConfig(ctx, path, data); err != nil {
			return nil, fmt.Errorf("create empty config: %w", err)
		}
		return encodeJSON(map[string]string{"outputSha256": fmt.Sprintf("%x", sha256.Sum256(data))}, "  ")
	}
	data, err := readInput(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	if o.expected != "" && !strings.EqualFold(o.expected, digest) {
		return nil, fmt.Errorf("expected input digest %q, found %s", o.expected, digest)
	}
	doc, err := parseLock(data)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if operation == "validate" || operation == "inspect" {
		if operation == "validate" {
			if err := doc.validate(); err != nil {
				return nil, fmt.Errorf("validate config: %w", err)
			}
			if _, err := encodeLock(doc, ""); err != nil {
				return nil, fmt.Errorf("validate encoded config: %w", err)
			}
		}
		return encodeJSON(config.Inspection{InputSHA256: digest, Toolchains: doc.inspect()}, "  ")
	}
	if o.id == "" {
		return nil, errors.New("--toolchain is required")
	}
	if operation == "get" {
		bundle, err := doc.group(o.id)
		if err != nil {
			return nil, fmt.Errorf("extract toolchain %q: %w", o.id, err)
		}
		return encodeLock(bundle, "")
	}
	var bundle *lockDocument
	if operation == "put" {
		if o.input == "" {
			return nil, errors.New("--input is required")
		}
		input, readErr := readInput(resolvePath(o.input))
		if readErr != nil {
			return nil, fmt.Errorf("read toolchain bundle: %w", readErr)
		}
		bundle, err = parseLock(input)
		if err != nil {
			return nil, fmt.Errorf("parse toolchain bundle: %w", err)
		}
	} else if operation != "remove" {
		return nil, fmt.Errorf("unknown operation %q", operation)
	}
	edited, err := doc.edit(o.id, bundle)
	if err != nil {
		return nil, fmt.Errorf("edit toolchain %q: %w", o.id, err)
	}
	candidate := data
	if edited != doc {
		candidate, err = encodeLock(edited, "    ")
		if err != nil {
			return nil, fmt.Errorf("encode edited config: %w", err)
		}
	}
	if err := replaceLock(ctx, path, digest, candidate); err != nil {
		return nil, fmt.Errorf("install edited config: %w", err)
	}
	return encodeJSON(map[string]string{"inputSha256": digest, "outputSha256": fmt.Sprintf("%x", sha256.Sum256(candidate))}, "  ")
}
