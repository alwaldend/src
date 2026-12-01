package clireceipt

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
)

// Envelope carries a command's result or its structured failure.
type Envelope[T any] struct {
	// OK indicates whether the CLI accepted the operation.
	OK bool `json:"ok"`
	// Data holds the operation-specific result.
	Data T `json:"data"`
	// Error holds the native failure details used for reconciliation.
	Error struct {
		// Code identifies the native failure category.
		Code string `json:"code"`
		// Details contains the command-specific failure summary.
		Details json.RawMessage `json:"details"`
	} `json:"error"`
}

// Decode returns the command-specific data from a successful JSON receipt.
func Decode[T any](data []byte) (T, error) {
	var receipt Envelope[T]
	if err := json.Unmarshal(data, &receipt); err != nil {
		return receipt.Data, fmt.Errorf("decode ComfyUI CLI receipt: %w", err)
	}
	if !receipt.OK {
		return receipt.Data, errors.New("ComfyUI CLI reported failure")
	}
	return receipt.Data, nil
}

// Upload contains the remote paths assigned to uploaded files.
type Upload struct {
	// Uploads lists files in the order submitted to the CLI.
	Uploads []struct {
		// Name is the server-assigned basename.
		Name string `json:"cloud_name"`
		// Subfolder locates the file in the server's input storage.
		Subfolder string `json:"subfolder"`
	} `json:"uploads"`
}

// Reference returns the workflow input path for a single-file upload.
func (u Upload) Reference() (string, error) {
	if len(u.Uploads) != 1 || u.Uploads[0].Name == "" {
		return "", errors.New("upload did not return one reference filename")
	}
	return path.Join(u.Uploads[0].Subfolder, u.Uploads[0].Name), nil
}

// Job identifies a native prompt and its execution status.
type Job struct {
	// PromptID is the server-assigned prompt identifier.
	PromptID string `json:"prompt_id"`
	// Status reports the state observed by this command.
	Status string `json:"status"`
}

// Wait lists terminal observations from the jobs wait command.
type Wait struct {
	// Jobs contains one entry per requested prompt.
	Jobs []struct {
		// Job binds this observation to its prompt and execution state.
		Job
		// OK records whether this prompt completed successfully.
		OK bool `json:"ok"`
	} `json:"jobs"`
}

// Download lists the media retrieved for a native prompt.
type Download struct {
	// Files contains one entry per downloaded output.
	Files []struct {
		// Path identifies the file on the caller's filesystem.
		Path string `json:"path"`
	} `json:"files"`
}
