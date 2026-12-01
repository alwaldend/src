package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"git.alwaldend.com/alwaldend/src/tools/rules_binary_toolchain/pkg/config"
)

// binaryEditor identifies the independently runnable offline editor.
type binaryEditor string

// run invokes an editor subcommand against an explicit checkout path.
func (e binaryEditor) run(ctx context.Context, lock, command string, args ...string) ([]byte, error) {
	if !filepath.IsAbs(lock) {
		return nil, fmt.Errorf("binary toolchain lock must be absolute: %q", lock)
	}
	out, err := runInCheckout(ctx, filepath.Dir(lock), string(e), append([]string{command, "--lock", lock}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("binary_toolchain %s %q: %w", command, lock, err)
	}
	return out, nil
}

// inspect obtains a digest and active archive selections from the lock owner.
func (e binaryEditor) inspect(ctx context.Context, lock string) (*config.Inspection, error) {
	out, err := e.run(ctx, lock, "inspect")
	if err != nil {
		return nil, fmt.Errorf("inspect binary config: %w", err)
	}
	var inventory config.Inspection
	if err := json.Unmarshal(out, &inventory); err != nil {
		return nil, fmt.Errorf("decode inspection of %q: %w", lock, err)
	}
	return &inventory, nil
}

// get obtains the complete named group, with lossless native action arguments.
func (e binaryEditor) get(ctx context.Context, lock, id string) (*config.Document, error) {
	out, err := e.run(ctx, lock, "get", "--toolchain", id)
	if err != nil {
		return nil, fmt.Errorf("export %s group: %w", id, err)
	}
	var doc config.Document
	dec := json.NewDecoder(bytes.NewReader(out))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode %s group: %w", id, err)
	}
	return &doc, nil
}

// errMapping marks a valid archive without an unambiguous publisher mapping.
var errMapping = errors.New("manual publisher mapping required")

// binaryGroup is the complete group and release mapping for one active declaration.
type binaryGroup struct {
	// doc retains all current and historical platform records from the editor.
	doc *config.Document
	// source identifies the publisher tag and files shared by the active archives.
	source releaseSource
	// hostBinaries lists declared binaries the staged host can verify through Bazel.
	hostBinaries []string
}

// downloadURL reads the native single-URL or singleton mirror-list representations.
func downloadURL(args map[string]any) (string, error) {
	v := args["url"]
	if list, ok := v.([]any); ok && len(list) == 1 {
		v = list[0]
	}
	address, ok := v.(string)
	if !ok || address == "" {
		return "", fmt.Errorf("%w: download must identify one release asset URL", errMapping)
	}
	return address, nil
}

// group collects every active download, requiring complete coverage across platforms.
func (e binaryEditor) group(ctx context.Context, lock, id, from string) (*binaryGroup, error) {
	doc, err := e.get(ctx, lock, id)
	if err != nil {
		return nil, fmt.Errorf("read %s configuration: %w", id, err)
	}
	if len(doc.Toolchains) != 1 || doc.Toolchains[0].Name != id || doc.Toolchains[0].Version != from {
		return nil, fmt.Errorf("expected active %s version %q in %q", id, from, lock)
	}
	group := &binaryGroup{
		doc: doc, source: releaseSource{current: from, files: make(map[string]string)},
		hostBinaries: hostBinaries(doc, id, from),
	}
	for _, archive := range doc.Archives {
		if archive.ToolchainVersion != from {
			continue
		}
		hasDownload := false
		for _, action := range archive.Actions {
			if group.source.mentionsVersion(action.Extract) || group.source.mentionsVersion(action.Execute) {
				return nil, fmt.Errorf("%w: %s has versioned action arguments that require a manual edit", errMapping, archive.ArchiveName)
			}
			if len(action.DownloadAndExtract) > 0 && len(action.Download) > 0 {
				return nil, fmt.Errorf("%w: %s has competing download actions", errMapping, archive.ArchiveName)
			}
			for _, args := range []map[string]any{action.DownloadAndExtract, action.Download} {
				if len(args) == 0 {
					continue
				}
				addr, err := downloadURL(args)
				if err != nil {
					return nil, fmt.Errorf("map %s archive %s: %w", id, archive.ArchiveName, err)
				}
				if err := group.source.addDownload(addr); err != nil {
					return nil, fmt.Errorf("map %s archive %s: %w", id, archive.ArchiveName, err)
				}
				hasDownload = true
			}
		}
		if !hasDownload {
			return nil, fmt.Errorf("%w: %s has no release downloads", errMapping, archive.ArchiveName)
		}
	}
	return group, nil
}

// targetDownload updates publisher-owned fields while retaining other native arguments.
func (group *binaryGroup) targetDownload(args map[string]any, assets map[string]verifiedAsset, to string) (map[string]any, error) {
	if len(args) == 0 {
		return args, nil
	}
	address, err := downloadURL(args)
	if err != nil {
		return nil, fmt.Errorf("read original download: %w", err)
	}
	asset, ok := assets[address]
	if !ok {
		return nil, fmt.Errorf("missing verified asset for %q", address)
	}
	updated := maps.Clone(args)
	if _, list := args["url"].([]any); list {
		updated["url"] = []any{asset.url}
	} else {
		updated["url"] = asset.url
	}
	delete(updated, "sha256")
	updated["integrity"] = asset.integrity
	for _, key := range []string{"output", "strip_prefix", "stripPrefix", "add_prefix", "canonical_id"} {
		if value, ok := args[key].(string); ok {
			updated[key] = group.source.assetName(value, to)
		}
	}
	return updated, nil
}

// targetArchive copies the selected record, updating asset pins and versioned binary paths.
func (group *binaryGroup) targetArchive(archive config.Archive, to string, assets map[string]verifiedAsset) (config.Archive, error) {
	archive.ToolchainVersion = to
	archive.Binaries = slices.Clone(archive.Binaries)
	for i, bin := range archive.Binaries {
		bin.Path = group.source.assetName(bin.Path, to)
		bin.RuntimeFiles = slices.Clone(bin.RuntimeFiles)
		for j, pattern := range bin.RuntimeFiles {
			bin.RuntimeFiles[j] = group.source.assetName(pattern, to)
		}
		archive.Binaries[i] = bin
	}
	archive.Actions = slices.Clone(archive.Actions)
	for i, action := range archive.Actions {
		var err error
		action.Download, err = group.targetDownload(action.Download, assets, to)
		if err != nil {
			return config.Archive{}, fmt.Errorf("prepare raw download: %w", err)
		}
		action.DownloadAndExtract, err = group.targetDownload(action.DownloadAndExtract, assets, to)
		if err != nil {
			return config.Archive{}, fmt.Errorf("prepare archive download: %w", err)
		}
		archive.Actions[i] = action
	}
	return archive, nil
}

// replacement builds the target group, keeping all existing pins and ordered actions.
func (group *binaryGroup) replacement(to string, assets map[string]verifiedAsset) (*config.Document, error) {
	if len(assets) != len(group.source.files) {
		return nil, fmt.Errorf("verified assets do not cover the configured downloads")
	}
	candidate := &config.Document{
		Toolchains: []config.Toolchain{{Name: group.doc.Toolchains[0].Name, Version: to}},
		Archives:   slices.Clone(group.doc.Archives),
	}
	existing := make(map[string]config.Archive)
	for _, archive := range candidate.Archives {
		if archive.ToolchainVersion == to {
			existing[archive.ArchiveName] = archive
		}
	}
	matched := 0
	for _, archive := range group.doc.Archives {
		if archive.ToolchainVersion != group.source.current {
			continue
		}
		next, err := group.targetArchive(archive, to, assets)
		if err != nil {
			return nil, fmt.Errorf("prepare %s archive %q: %w", to, archive.ArchiveName, err)
		}
		if len(existing) == 0 {
			candidate.Archives = append(candidate.Archives, next)
		} else if !reflect.DeepEqual(existing[archive.ArchiveName], next) {
			return nil, fmt.Errorf("existing %s archive %q differs from the verified target", to, archive.ArchiveName)
		} else {
			matched++
		}
	}
	if matched != len(existing) {
		return nil, fmt.Errorf("existing %s platform set differs from the verified target", to)
	}
	return candidate, nil
}

// putGroup delegates replacement to the editor and verifies its validated group.
func (e binaryEditor) putGroup(ctx context.Context, lock, digest, to string, group *binaryGroup, assets map[string]verifiedAsset) error {
	id := group.doc.Toolchains[0].Name
	candidate, err := group.replacement(to, assets)
	if err != nil {
		return fmt.Errorf("prepare %s %s group: %w", id, to, err)
	}
	f, err := os.CreateTemp(filepath.Dir(lock), ".binary-toolchain-group-*")
	if err != nil {
		return fmt.Errorf("create editor input: %w", err)
	}
	defer os.Remove(f.Name())
	if err := errors.Join(json.NewEncoder(f).Encode(candidate), f.Close()); err != nil {
		return fmt.Errorf("write editor input: %w", err)
	}
	if _, err := e.run(ctx, lock, "put", "--input", f.Name(), "--toolchain", id, "--expect-sha256", digest); err != nil {
		return fmt.Errorf("stage %s %s: %w", id, to, err)
	}
	if _, err := e.run(ctx, lock, "validate"); err != nil {
		return fmt.Errorf("validate staged %s configuration: %w", id, err)
	}
	result, err := e.get(ctx, lock, id)
	if err != nil {
		return fmt.Errorf("read staged %s %s: %w", id, to, err)
	}
	if !reflect.DeepEqual(candidate, result) {
		return fmt.Errorf("staged %s %s group differs from the verified group", id, to)
	}
	return nil
}
