package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"git.alwaldend.com/alwaldend/src/projects/comfyui_tools/pkg/clireceipt"
	"github.com/spf13/cobra"
)

// renderCommand runs the packaged CLI stages through the invocation's existing HTTPS bridge.
func renderCommand(cli, profile, catalog string, env []string) (*cobra.Command, error) {
	var workflow, outputDir string
	var slots, images []string
	cmd := &cobra.Command{
		Use:           "render",
		Short:         "Run a rental workflow and download its output files",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !filepath.IsAbs(outputDir) {
				return errors.New("--output-dir must be an absolute path")
			}
			if !filepath.IsAbs(workflow) {
				if catalog == "" || !fs.ValidPath(workflow) || strings.Count(workflow, "/") != 1 {
					return errors.New("--workflow requires an absolute path or a packaged PROFILE/WORKFLOW")
				}
				root, err := resolveRunfile(catalog)
				if err != nil {
					return fmt.Errorf("resolve packaged workflow catalog: %w", err)
				}
				workflow = filepath.Join(root, strings.TrimSuffix(workflow, ".json")+".json")
			}
			for _, slot := range slots {
				if !validAssignment(slot) {
					return errors.New("--slot requires ADDRESS=VALUE")
				}
			}
			for _, image := range images {
				_, path, _ := strings.Cut(image, "=")
				if !validAssignment(image) || !filepath.IsAbs(path) {
					return errors.New("--image requires ADDRESS=/absolute/path")
				}
			}
			if _, err := os.Stat(workflow); err != nil {
				return fmt.Errorf("open workflow: %w", err)
			}
			if err := os.MkdirAll(outputDir, 0o700); err != nil {
				return fmt.Errorf("prepare output directory: %w", err)
			}
			ctx := cmd.Context()
			for _, image := range images {
				address, path, _ := strings.Cut(image, "=")
				upload, err := renderCLI[clireceipt.Upload](ctx, cli, env, "upload", path)
				if err != nil {
					return fmt.Errorf("stage reference image: %w", err)
				}
				reference, err := upload.Reference()
				if err != nil {
					return fmt.Errorf("bind uploaded reference: %w", err)
				}
				slots = append(slots, address+"="+reference)
			}
			if len(slots) > 0 {
				args := append([]string{"workflow", "set-slot", "--stdout", workflow}, slots...)
				edited, err := renderCLI[editedWorkflow](ctx, cli, env, args...)
				if err != nil {
					return fmt.Errorf("set workflow inputs: %w", err)
				}
				if len(edited.Workflow) == 0 || string(edited.Workflow) == "null" {
					return errors.New("set-slot did not return a workflow")
				}
				workflow = filepath.Join(profile, "workflow.json")
				if err := os.WriteFile(workflow, edited.Workflow, 0o600); err != nil {
					return fmt.Errorf("write temporary workflow: %w", err)
				}
			}
			job, err := renderCLI[clireceipt.Job](ctx, cli, env, "run", "--workflow", workflow, "--wait")
			if err != nil {
				return fmt.Errorf("run workflow: %w", err)
			}
			promptID := job.PromptID
			if job.Status != "completed" || promptID == "" {
				return fmt.Errorf("workflow did not report completion (prompt ID %q)", promptID)
			}
			download, err := renderCLI[clireceipt.Download](ctx, cli, env, "download", "-o", outputDir, "--", promptID)
			if err != nil {
				return fmt.Errorf("download completed prompt %q: %w", promptID, err)
			}
			paths := make([]string, 0, len(download.Files))
			for _, file := range download.Files {
				paths = append(paths, file.Path)
			}
			if len(paths) == 0 {
				return fmt.Errorf("download for prompt %q returned no files", promptID)
			}
			result := map[string]any{"prompt_id": promptID, "files": paths}
			if err := json.NewEncoder(cmd.OutOrStdout()).Encode(result); err != nil {
				return fmt.Errorf("write render result: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&workflow, "workflow", "", "Packaged PROFILE/WORKFLOW (optional .json) or absolute workflow path")
	cmd.Flags().StringVar(&outputDir, "output-dir", "", "Absolute directory for downloaded files")
	cmd.Flags().StringArrayVar(&slots, "slot", nil, "Override a native workflow input (ADDRESS=VALUE, repeatable)")
	cmd.Flags().StringArrayVar(&images, "image", nil, "Upload a local image and set its native workflow input (ADDRESS=/absolute/path, repeatable)")
	for _, name := range []string{"workflow", "output-dir"} {
		if err := cmd.MarkFlagRequired(name); err != nil {
			return nil, fmt.Errorf("configure render flag %q: %w", name, err)
		}
	}
	return cmd, nil
}

// validAssignment checks the shape of a slot assignment before any upload or generation.
func validAssignment(assignment string) bool {
	address, _, ok := strings.Cut(assignment, "=")
	return ok && address != "" && !strings.HasPrefix(address, "-")
}

// editedWorkflow contains the result of the native set-slot command.
type editedWorkflow struct {
	// Workflow holds the edited workflow document.
	Workflow json.RawMessage `json:"workflow_json"`
}

// renderCLI runs a single pinned CLI command and consumes its JSON response.
func renderCLI[T any](ctx context.Context, cli string, env []string, args ...string) (T, error) {
	child := exec.CommandContext(ctx, cli, append([]string{"--json"}, args...)...)
	child.Env = env
	// A render error can include the private workflow or a remote diagnostic.
	// Report the operation at its caller and retain only the process error.
	const maxRenderJSON = 64 << 20
	output := commandOutput{limit: maxRenderJSON}
	child.Stdout = &output
	if err := child.Run(); err != nil {
		var result T
		return result, fmt.Errorf("run packaged ComfyUI CLI: %w", err)
	}
	result, err := clireceipt.Decode[T](output.buffer.Bytes())
	if err != nil {
		return result, fmt.Errorf("read packaged CLI result: %w", err)
	}
	return result, nil
}

// commandOutput accepts a single bounded response from a managed child process.
type commandOutput struct {
	// buffer holds the bytes already received.
	buffer bytes.Buffer
	// limit bounds the retained response size in bytes.
	limit int
}

// Write fails when another chunk would exceed the response limit.
func (out *commandOutput) Write(data []byte) (int, error) {
	if len(data) > out.limit-out.buffer.Len() {
		return 0, fmt.Errorf("child output exceeds %d bytes", out.limit)
	}
	n, err := out.buffer.Write(data)
	if err != nil {
		return n, fmt.Errorf("retain child output: %w", err)
	}
	return n, nil
}
