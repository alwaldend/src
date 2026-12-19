package main

import (
	"errors"
	"fmt"
	"os"

	"git.alwaldend.com/alwaldend/src/tools/books/internal/epub"
	"github.com/spf13/cobra"
)

// main exposes only the positional arguments of the Bazel export action.
func main() {
	cmd := &cobra.Command{
		Use:          "epub MANIFEST OUTPUT MODIFIED",
		Args:         cobra.ExactArgs(3),
		SilenceUsage: true,
		RunE:         export,
	}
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
