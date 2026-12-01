package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// updatePlan is a replayable selection of exact upgrades, grouped by the file that owns them.
type updatePlan struct {
	// SchemaVersion identifies the plan format.
	SchemaVersion int `json:"schemaVersion"`
	// Owners lists the owner inputs selected for this batch.
	Owners []planOwner `json:"owners"`
}

// planOwner records the precondition shared by all edits to one input.
type planOwner struct {
	// Tool identifies the native owner of the file.
	Tool string `json:"tool"`
	// File is a canonical, slash-separated repository path.
	File string `json:"file"`
	// InputSHA256 identifies the exact input bytes at planning time.
	InputSHA256 string `json:"inputSha256"`
	// Updates lists the named declarations and their selected versions.
	Updates []planUpdate `json:"updates"`
}

// planUpdate selects one declaration for an exact upgrade.
type planUpdate struct {
	// ID is the declaration's name within its owner.
	ID string `json:"id"`
	// From is its expected active version.
	From string `json:"from"`
	// To is the selected target version.
	To string `json:"to"`
}

// readJSONFile decodes a bounded regular file containing one typed document.
func readJSONFile(filename string, maxBytes int64, dst any) error {
	info, err := os.Stat(filename)
	if err != nil {
		return fmt.Errorf("stat %q: %w", filename, err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxBytes {
		return fmt.Errorf("%q must be a regular file of at most %d bytes", filename, maxBytes)
	}
	f, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("open %q: %w", filename, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return fmt.Errorf("read %q: %w", filename, err)
	}
	if int64(len(data)) > maxBytes || !json.Valid(data) {
		return fmt.Errorf("%q must contain one JSON document of at most %d bytes", filename, maxBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("decode %q: %w", filename, err)
	}
	return nil
}

// readPlan checks the wire format before exposing a plan to the adapter.
func readPlan(filename string) (*updatePlan, error) {
	var plan updatePlan
	if err := readJSONFile(filename, 8<<20, &plan); err != nil {
		return nil, fmt.Errorf("read dependency plan: %w", err)
	}
	if err := plan.validate(); err != nil {
		return nil, fmt.Errorf("validate plan %q: %w", filename, err)
	}
	return &plan, nil
}

// validate checks plan structure independently of repository and publisher state.
func (p *updatePlan) validate() error {
	if p.SchemaVersion != 1 || p.Owners == nil {
		return fmt.Errorf("expected schemaVersion 1 and an owners array")
	}
	seenOwners := make(map[string]bool, len(p.Owners))
	for _, owner := range p.Owners {
		if owner.Tool != binaryManager {
			return fmt.Errorf("unknown owner tool %q", owner.Tool)
		}
		if !fs.ValidPath(owner.File) || owner.File == "." || strings.ContainsAny(owner.File, "\\\x00") || seenOwners[owner.File] {
			return fmt.Errorf("invalid or duplicate owner path %q", owner.File)
		}
		seenOwners[owner.File] = true
		digest, err := hex.DecodeString(owner.InputSHA256)
		if err != nil || len(digest) != sha256.Size || owner.InputSHA256 != strings.ToLower(owner.InputSHA256) {
			return fmt.Errorf("invalid inputSha256 for %q", owner.File)
		}
		if owner.Updates == nil {
			return fmt.Errorf("missing updates array for %q", owner.File)
		}
		seen := make(map[string]bool, len(owner.Updates))
		for _, update := range owner.Updates {
			if strings.TrimSpace(update.ID) == "" || seen[update.ID] {
				return fmt.Errorf("empty or duplicate declaration %q in %q", update.ID, owner.File)
			}
			seen[update.ID] = true
			if update.From == "" || update.To == "" || update.From == update.To {
				return fmt.Errorf("expected distinct source and target versions for %q in %q", update.ID, owner.File)
			}
		}
	}
	return nil
}

// checkScope requires every planned owner to remain within its configured manager roots.
func (p *updatePlan) checkScope(config *updaterConfig) error {
	for _, owner := range p.Owners {
		if !config.includes(owner.Tool, owner.File) {
			return fmt.Errorf("%s owner %q is outside the configured directories in %s", owner.Tool, owner.File, configPath)
		}
	}
	return nil
}

// writePlan replaces the requested output only after the entire plan has been encoded.
func writePlan(root, filename string, tracked map[string]bool, p *updatePlan) error {
	if err := p.validate(); err != nil {
		return fmt.Errorf("validate plan before saving: %w", err)
	}
	target, err := planDestination(root, filename, tracked)
	if err != nil {
		return fmt.Errorf("select plan destination: %w", err)
	}
	f, err := os.CreateTemp(filepath.Dir(target), ".deps-updater-plan-*")
	if err != nil {
		return fmt.Errorf("create temporary plan for %q: %w", target, err)
	}
	defer os.Remove(f.Name())
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	if err := errors.Join(encoder.Encode(p), f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("write temporary plan for %q: %w", target, err)
	}
	if err := os.Rename(f.Name(), target); err != nil {
		return fmt.Errorf("install plan at %q: %w", target, err)
	}
	return nil
}

// planDestination resolves directory aliases before checking the destination against the inventory.
func planDestination(root, filename string, tracked map[string]bool) (string, error) {
	if !filepath.IsAbs(filename) {
		filename = filepath.Join(root, filename)
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(filename))
	if err != nil {
		return "", fmt.Errorf("resolve directory for %q: %w", filename, err)
	}
	target := filepath.Join(parent, filepath.Base(filename))
	for _, candidate := range []string{filename, target} {
		rel, err := filepath.Rel(root, candidate)
		if err != nil {
			return "", fmt.Errorf("locate %q relative to repository: %w", candidate, err)
		}
		rel = filepath.ToSlash(rel)
		if rel == configPath || tracked[rel] || strings.Contains("/"+filepath.ToSlash(candidate)+"/", "/.git/") ||
			strings.HasPrefix(rel+"/", "out/deps_updater/cache/") ||
			strings.HasPrefix(rel+"/", "out/deps_updater/transaction/") {
			return "", fmt.Errorf("plan destination %q is reserved", candidate)
		}
	}
	for _, alias := range []string{"bazel-bin", "bazel-out", "bazel-testlogs", "bazel-" + filepath.Base(root)} {
		outputDir, err := filepath.EvalSymlinks(filepath.Join(root, alias))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("resolve Bazel output %q: %w", alias, err)
		}
		if target == outputDir || strings.HasPrefix(target, outputDir+string(filepath.Separator)) {
			return "", fmt.Errorf("plan destination %q is a Bazel output", target)
		}
	}
	info, err := os.Lstat(target)
	if err == nil && !info.Mode().IsRegular() {
		return "", fmt.Errorf("existing plan destination %q must be a regular file", target)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect plan destination %q: %w", target, err)
	}
	return target, nil
}
