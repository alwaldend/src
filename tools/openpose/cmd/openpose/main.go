package main

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"git.alwaldend.com/alwaldend/src/tools/openpose/internal/pose"
	"github.com/spf13/cobra"
)

// main runs the command and reports failures to the caller.
func main() {
	if err := execute(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// execute configures the render command and resolves its paths at invocation.
func execute(ctx context.Context) error {
	root := &cobra.Command{
		Use:           "openpose",
		Short:         "Work with OpenPose body keypoints",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	var inputPath, outputPath string
	render := &cobra.Command{
		Use:   "render --input pose.json --output pose.png",
		Short: "Render one OpenPose frame as a PNG skeleton map",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return renderFile(cmd.Context(), callerPath(inputPath), callerPath(outputPath))
		},
	}
	render.Flags().StringVar(&inputPath, "input", "", "OpenPose JSON file to read")
	render.Flags().StringVar(&outputPath, "output", "", "PNG skeleton map to write")
	for _, name := range []string{"input", "output"} {
		if err := render.MarkFlagRequired(name); err != nil {
			return fmt.Errorf("require --%s: %w", name, err)
		}
	}
	root.AddCommand(render)
	if err := root.ExecuteContext(ctx); err != nil {
		return fmt.Errorf("openpose: %w", err)
	}
	return nil
}

// callerPath interprets relative paths from the directory that invoked Bazel.
func callerPath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(os.Getenv("BUILD_WORKING_DIRECTORY"), path)
}

// renderFile reads a pose, encodes the image beside its destination, and
// installs the complete PNG in one rename.
func renderFile(ctx context.Context, inputPath, outputPath string) (result error) {
	input, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open pose %q: %w", inputPath, err)
	}
	defer func() {
		if err := input.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close pose %q: %w", inputPath, err))
		}
	}()
	inputInfo, err := input.Stat()
	if err != nil {
		return fmt.Errorf("inspect pose %q: %w", inputPath, err)
	}
	outputInfo, err := os.Stat(outputPath)
	switch {
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("inspect destination %q: %w", outputPath, err)
	case err == nil && os.SameFile(inputInfo, outputInfo):
		return fmt.Errorf("input and output refer to the same file %q", inputPath)
	case err == nil && !outputInfo.Mode().IsRegular():
		return fmt.Errorf("destination %q must be a regular file", outputPath)
	}
	canvas, err := pose.Render(input)
	if err != nil {
		return fmt.Errorf("render pose %q: %w", inputPath, err)
	}
	output, err := os.CreateTemp(filepath.Dir(outputPath), ".openpose-*.png")
	if err != nil {
		return fmt.Errorf("create temporary PNG for %q: %w", outputPath, err)
	}
	defer func() {
		if result != nil {
			if err := os.Remove(output.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
				result = errors.Join(result, fmt.Errorf("remove temporary PNG %q: %w", output.Name(), err))
			}
		}
	}()
	if err := errors.Join(png.Encode(output, canvas), output.Close()); err != nil {
		return fmt.Errorf("write PNG for %q: %w", outputPath, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("render %q: %w", inputPath, err)
	}
	if err := os.Rename(output.Name(), outputPath); err != nil {
		return fmt.Errorf("install PNG %q: %w", outputPath, err)
	}
	return nil
}
