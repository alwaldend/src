package main

import (
	"errors"
	"fmt"
	"os"

	"git.alwaldend.com/alwaldend/src/tools/books/internal/epub"
	"github.com/spf13/cobra"
)

// main exposes the manifest and EPUB actions.
func main() {
	cmd := &cobra.Command{
		Use:          "book",
		Short:        "Assemble book manifests and export editions",
		SilenceUsage: true,
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "manifest DRAFT OUTPUT",
			Short: "Resolve Markdown chapter titles and write the book manifest",
			Args:  cobra.ExactArgs(2),
			RunE:  resolve,
		},
		&cobra.Command{
			Use:   "epub MANIFEST OUTPUT MODIFIED",
			Short: "Export an EPUB using the supplied UTC modification time",
			Args:  cobra.ExactArgs(3),
			RunE:  export,
		},
	)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// export opens the action files relative to the execution root.
func export(cmd *cobra.Command, args []string) (result error) {
	manifest, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("read book manifest %q: %w", args[0], err)
	}
	output, err := os.Create(args[1])
	if err != nil {
		return fmt.Errorf("create %q: %w", args[1], err)
	}
	defer func() {
		if err := output.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close %q: %w", args[1], err))
		}
	}()
	if err := epub.Write(cmd.Context(), output, os.DirFS("."), manifest, args[2]); err != nil {
		return fmt.Errorf("export %q: %w", args[0], err)
	}
	return nil
}

// resolve writes a manifest with final navigation titles for all exporters.
func resolve(cmd *cobra.Command, args []string) error {
	draft, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("read draft %q: %w", args[0], err)
	}
	data, err := epub.ResolveManifest(cmd.Context(), os.DirFS("."), draft)
	if err != nil {
		return fmt.Errorf("resolve draft %q: %w", args[0], err)
	}
	if err := os.WriteFile(args[1], data, 0o644); err != nil {
		return fmt.Errorf("write manifest %q: %w", args[1], err)
	}
	return nil
}
