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
		Short:        "Prepare translations, assemble manifests and export editions",
		SilenceUsage: true,
	}
	cmd.AddCommand(
		translationCommand("scan", "Inspect pinned originals for damaged text and overlaps"),
		translationCommand("separators", "Compare aligned scene breaks and check editorial decisions"),
		translationCommand("replace", "Preview or publish an editorial source correction"),
		translationCommand("normalize", "Preview or publish cleaned originals before translating"),
		translationCommand("verify", "Check EPUBs against pinned Markdown in reading order"),
		translationCommand("package", "Export pinned translations as Markdown and a bilingual ZIP"),
		translationCommand("prepare", "Stage the next pinned source and show continuity paths"),
		translationCommand("preview", "Find recurring terms in staged sources for advance review"),
		translationCommand("readback", "Verify a published range against the approved local pairs"),
		translationCommand("next", "Wait for local work for one sequential translation role"),
		translationCommand("advance", "Apply corrections, save a Markdown chunk and return the next translator range"),
		translationCommand("submit", "Hand off the completed draft or revision for validation"),
		translationCommand("stats", "Report local handoff times and optional session counters"),
		translationCommand("compare", "Show aligned blocks from a partial local draft without approving it"),
		translationCommand("concordance", "Find aligned passages and their neighbors in either language"),
		translationCommand("validate", "Check an aligned translation draft and acknowledge diagnostics"),
		translationCommand("review", "Inspect or approve an exact pair after independent bilingual review"),
		translationCommand("sample", "Check approved translations one blind sample at a time"),
		translationCommand("status", "Report publication and local translation progress"),
		translationCommand("publish", "Upload reviewed entries through the project writer"),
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
