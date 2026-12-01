package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// lockDocument is the configuration shared with the Bazel module extension.
type lockDocument struct {
	// Toolchains selects one active version per name.
	Toolchains []toolchain `json:"toolchains"`
	// Archives includes current and historical platform records.
	Archives []archive `json:"archives"`
}

// toolchain selects a version of a named tool.
type toolchain struct {
	// Name identifies this declaration.
	Name string `json:"name"`
	// Version selects the archives exposed by Bazel.
	Version string `json:"version"`
}

// archive describes one platform distribution of a toolchain.
type archive struct {
	// ToolchainName identifies the owning declaration.
	ToolchainName string `json:"toolchain_name"`
	// ToolchainVersion identifies the archived version.
	ToolchainVersion string `json:"toolchain_version"`
	// ArchiveName identifies the distribution within that version.
	ArchiveName string `json:"archive_name"`
	// Binaries describes the executables the archive supplies.
	Binaries []binary `json:"binaries,omitzero"`
	// Actions describes ordered Bazel repository operations and their keyword arguments.
	Actions []archiveAction `json:"actions,omitzero"`
	// Toolchain controls registration of the generated targets.
	Toolchain *constraints `json:"toolchain,omitempty"`
}

// archiveAction holds keyword arguments for a Bazel repository operation.
type archiveAction struct {
	// Download fetches a file.
	Download map[string]any `json:"download,omitzero"`
	// DownloadAndExtract fetches and unpacks an archive.
	DownloadAndExtract map[string]any `json:"download_and_extract,omitzero"`
	// Extract unpacks a local archive.
	Extract map[string]any `json:"extract,omitzero"`
	// Execute runs a command when Bazel materializes the repository.
	Execute map[string]any `json:"execute,omitzero"`
}

// binary identifies an executable and its runtime files within an archive.
type binary struct {
	// Name names the executable target.
	Name string `json:"name"`
	// Path locates the executable in the archive.
	Path string `json:"path"`
	// RuntimeFiles lists globs included in the executable's runfiles.
	RuntimeFiles []string `json:"runtime_files,omitzero"`
}

// constraints supplies optional attributes to Bazel's generated targets.
type constraints struct {
	// ExecCompatibleWith selects compatible execution platforms.
	ExecCompatibleWith []string `json:"exec_compatible_with,omitzero"`
	// Visibility lists packages allowed to use the targets.
	Visibility []string `json:"visibility,omitzero"`
}

// toolchainInfo is the machine-readable summary of an active selection.
type toolchainInfo struct {
	// ID is the original lock name, independently of any registration alias.
	ID string `json:"id"`
	// Version is the selected toolchain version.
	Version string `json:"version"`
	// Archives lists distributions matching that version.
	Archives []string `json:"archives"`
}

// repositoryAction identifies the Bazel calls that own their keyword arguments.
func repositoryAction(name string) bool {
	switch name {
	case "download", "download_and_extract", "extract", "execute":
		return true
	}
	return false
}

// checkMembers rejects ambiguous names and explicit nulls in ruleset fields.
// encoding/json accepts duplicates and folds struct field names by default.
// Bazel keyword values may themselves contain arbitrary keys or nulls.
func checkMembers(dec *json.Decoder, token json.Token, depth int, bazelValue bool) error {
	if depth > 64 {
		return fmt.Errorf("lock JSON nesting exceeds 64 levels")
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return nil
	}
	var names map[string]bool
	if token == json.Delim('{') {
		names = make(map[string]bool)
	}
	for dec.More() {
		childIsBazelValue := bazelValue
		if names != nil {
			key, err := dec.Token()
			if err != nil {
				return fmt.Errorf("read member name: %w", err)
			}
			name := key.(string) // An object member's name is always a string.
			if names[name] {
				return fmt.Errorf("duplicate JSON field %q", name)
			}
			names[name] = true
			if !bazelValue && strings.Trim(name, "abcdefghijklmnopqrstuvwxyz_") != "" {
				return fmt.Errorf("unknown ruleset field %q", name)
			}
			childIsBazelValue = bazelValue || repositoryAction(name)
		}
		value, err := dec.Token()
		if err != nil {
			return fmt.Errorf("read member value: %w", err)
		}
		if value == nil && !bazelValue {
			return fmt.Errorf("unexpected null at byte %d", dec.InputOffset())
		}
		if err := checkMembers(dec, value, depth+1, childIsBazelValue); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

// parseLock decodes the JSON straight into the structs used by all commands.
func parseLock(data []byte) (*lockDocument, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("lock contains invalid UTF-8")
	}
	reader := bytes.NewReader(data)
	dec := json.NewDecoder(reader)
	dec.UseNumber()
	dec.DisallowUnknownFields()
	var doc lockDocument
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode lock: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after lock at byte %d", dec.InputOffset())
	}
	if doc.Toolchains == nil && doc.Archives == nil {
		return nil, fmt.Errorf("empty binary toolchain lock")
	}
	reader.Reset(data)
	syntax := json.NewDecoder(reader)
	syntax.UseNumber()
	root, err := syntax.Token()
	if err != nil {
		return nil, fmt.Errorf("read root object: %w", err)
	}
	if err := checkMembers(syntax, root, 0, false); err != nil {
		return nil, fmt.Errorf("validate lock JSON: %w", err)
	}
	if err := doc.check(false); err != nil {
		return nil, fmt.Errorf("validate lock records: %w", err)
	}
	return &doc, nil
}

// check validates identities and, when requested, references across records.
func (doc *lockDocument) check(references bool) error {
	active := make(map[string]string, len(doc.Toolchains))
	for _, tool := range doc.Toolchains {
		if tool.Name == "" || tool.Version == "" {
			return fmt.Errorf("toolchain requires a name and a version")
		}
		if _, ok := active[tool.Name]; ok {
			return fmt.Errorf("duplicate toolchain %q", tool.Name)
		}
		active[tool.Name] = tool.Version
	}
	archives := make(map[[3]string]bool, len(doc.Archives))
	matched := make(map[string]bool, len(active))
	for _, a := range doc.Archives {
		if a.ToolchainName == "" || a.ToolchainVersion == "" || a.ArchiveName == "" {
			return fmt.Errorf("archive requires toolchain_name, toolchain_version and archive_name")
		}
		key := [3]string{a.ToolchainName, a.ToolchainVersion, a.ArchiveName}
		if archives[key] {
			return fmt.Errorf("duplicate archive %q for toolchain %q version %q", a.ArchiveName, a.ToolchainName, a.ToolchainVersion)
		}
		archives[key] = true
		if err := a.check(); err != nil {
			return fmt.Errorf("archive %q: %w", a.ArchiveName, err)
		}
		version, ok := active[a.ToolchainName]
		if references && !ok {
			return fmt.Errorf("archive refers to undeclared toolchain %q", a.ToolchainName)
		}
		if a.ToolchainVersion == version {
			matched[a.ToolchainName] = true
		}
	}
	if references {
		for _, t := range doc.Toolchains {
			if !matched[t.Name] {
				return fmt.Errorf("toolchain %q version %q has no matching archives", t.Name, t.Version)
			}
		}
	}
	return nil
}

// check validates the ruleset-owned fields without interpreting native Bazel arguments.
func (a archive) check() error {
	if a.Toolchain != nil && (slices.Contains(a.Toolchain.ExecCompatibleWith, "") || slices.Contains(a.Toolchain.Visibility, "")) {
		return fmt.Errorf("toolchain constraints contain an empty label")
	}
	names := make(map[string]bool, len(a.Binaries))
	for _, bin := range a.Binaries {
		if bin.Name == "" || bin.Path == "" || slices.Contains(bin.RuntimeFiles, "") {
			return fmt.Errorf("binary requires a name, path and nonempty runtime file globs")
		}
		if names[bin.Name] {
			return fmt.Errorf("duplicate binary %q", bin.Name)
		}
		names[bin.Name] = true
	}
	return nil
}

// validate checks the complete configuration before it is exported or installed.
func (doc *lockDocument) validate() error { return doc.check(true) }

// inspect lists the registered toolchains and their active archives in name order.
func (doc *lockDocument) inspect() []toolchainInfo {
	archives := make(map[[2]string][]string)
	for _, a := range doc.Archives {
		key := [2]string{a.ToolchainName, a.ToolchainVersion}
		archives[key] = append(archives[key], a.ArchiveName)
	}
	infos := make([]toolchainInfo, 0, len(doc.Toolchains))
	for _, t := range doc.Toolchains {
		names := append([]string{}, archives[[2]string{t.Name, t.Version}]...)
		sort.Strings(names)
		infos = append(infos, toolchainInfo{ID: t.Name, Version: t.Version, Archives: names})
	}
	sort.Slice(infos, func(i, j int) bool { return infos[i].ID < infos[j].ID })
	return infos
}
