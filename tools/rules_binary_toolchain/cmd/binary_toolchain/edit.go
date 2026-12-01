package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"git.alwaldend.com/alwaldend/src/tools/rules_binary_toolchain/pkg/config"
)

// encodeJSON writes a JSON value using the requested indentation. Lock data may
// contain literal URL characters and arbitrary-precision numbers in action arguments.
func encodeJSON(value any, indent string) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", indent)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("encode JSON: %w", err)
	}
	return output.Bytes(), nil
}

// encodeLock prefers readable files and keeps an exported bundle small enough
// to import. At the exact size limit, the encoder's final newline is optional.
func encodeLock(doc *lockDocument, indent string) ([]byte, error) {
	data, err := encodeJSON(doc, indent)
	if err != nil {
		return nil, fmt.Errorf("encode lock: %w", err)
	}
	if len(data) <= inputLimit {
		return data, nil
	}
	if indent != "" {
		return encodeLock(doc, "")
	}
	data = bytes.TrimSuffix(data, []byte{'\n'})
	if len(data) > inputLimit {
		return nil, fmt.Errorf("encoded lock exceeds %d bytes", inputLimit)
	}
	return data, nil
}

// group constructs a self-contained bundle for get, including historical archives.
func (doc *lockDocument) group(id string) (*lockDocument, error) {
	selected := &lockDocument{Archives: []config.Archive{}}
	for _, t := range doc.Toolchains {
		if t.Name == id {
			selected.Toolchains = []config.Toolchain{t}
			break
		}
	}
	if len(selected.Toolchains) == 0 {
		return nil, fmt.Errorf("unknown toolchain %q", id)
	}
	for _, a := range doc.Archives {
		if a.ToolchainName == id {
			selected.Archives = append(selected.Archives, a)
		}
	}
	if err := selected.validate(); err != nil {
		return nil, fmt.Errorf("validate selected toolchain %q: %w", id, err)
	}
	return selected, nil
}

// replaceRecords fills the owner's existing positions in order. Additional
// records follow its last position, or are appended for a new owner.
func replaceRecords[T any](records, incoming []T, matches func(T) bool) []T {
	last := -1
	for i, record := range records {
		if matches(record) {
			last = i
		}
	}
	result := make([]T, 0, len(records))
	for i, record := range records {
		switch {
		case !matches(record):
			result = append(result, record)
		case i == last:
			result = append(result, incoming...)
			incoming = nil
		case len(incoming) > 0:
			result = append(result, incoming[0])
			incoming = incoming[1:]
		}
	}
	return append(result, incoming...)
}

// edit replaces or removes a complete named group and validates the result.
// It returns the original document on a no-op so the caller can keep its bytes.
func (doc *lockDocument) edit(id string, bundle *lockDocument) (*lockDocument, error) {
	matchesTool := func(t config.Toolchain) bool { return t.Name == id }
	var tools []config.Toolchain
	var archives []config.Archive
	if bundle != nil {
		if len(bundle.Toolchains) != 1 || bundle.Toolchains[0].Name != id {
			return nil, fmt.Errorf("bundle must declare exactly toolchain %q", id)
		}
		if err := bundle.validate(); err != nil {
			return nil, fmt.Errorf("validate bundle for %q: %w", id, err)
		}
		tools, archives = bundle.Toolchains, bundle.Archives
	} else if !slices.ContainsFunc(doc.Toolchains, matchesTool) {
		return nil, fmt.Errorf("unknown toolchain %q", id)
	}
	result := &lockDocument{
		Toolchains: replaceRecords(doc.Toolchains, tools, matchesTool),
		Archives:   replaceRecords(doc.Archives, archives, func(a config.Archive) bool { return a.ToolchainName == id }),
	}
	if err := result.validate(); err != nil {
		return nil, fmt.Errorf("validate edited lock: %w", err)
	}
	if reflect.DeepEqual(doc, result) {
		return doc, nil
	}
	return result, nil
}
