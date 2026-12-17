package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// versionLabel identifies the Talos release inside an imager configuration.
const versionLabel = "alpha.talos.dev/version"

// descriptor names a content-addressed blob in a Bazel-provided OCI layout.
type descriptor struct {
	// Digest is the SHA-256 reference from the containing index or manifest.
	Digest string
}

// imageConfig supplies release metadata for the Talos build.
type imageConfig struct {
	// Architecture identifies the guest supported by an installer base.
	Architecture string
	// Created fixes the build epoch at the upstream release.
	Created time.Time
	// Config carries upstream runtime metadata.
	Config struct {
		// Labels includes the Talos release version.
		Labels map[string]string
	}
}

// readImager accepts the single-platform, single-layer Sidero Labs layout.
func readImager(layout string) (string, imageConfig, error) {
	var config imageConfig
	var index struct {
		// Manifests contains the image selected by the caller's OCI pull.
		Manifests []descriptor
	}
	if err := readJSON(filepath.Join(layout, "index.json"), &index); err != nil {
		return "", config, fmt.Errorf("read imager index: %w", err)
	}
	if len(index.Manifests) != 1 {
		return "", config, fmt.Errorf("expected one imager manifest, found %d", len(index.Manifests))
	}
	var manifest struct {
		// Config identifies the release metadata.
		Config descriptor
		// Layers identifies the imager root filesystem.
		Layers []descriptor
	}
	if err := index.Manifests[0].decode(layout, &manifest); err != nil {
		return "", config, fmt.Errorf("read imager manifest: %w", err)
	}
	if len(manifest.Layers) != 1 {
		return "", config, fmt.Errorf("expected one imager layer, found %d", len(manifest.Layers))
	}
	if err := manifest.Config.decode(layout, &config); err != nil {
		return "", config, fmt.Errorf("read imager configuration: %w", err)
	}
	if config.Config.Labels[versionLabel] == "" || config.Created.IsZero() {
		return "", config, fmt.Errorf("imager lacks Talos version or creation time")
	}
	layer, err := manifest.Layers[0].path(layout)
	if err != nil {
		return "", config, fmt.Errorf("resolve imager layer: %w", err)
	}
	return layer, config, nil
}

// path restricts blob references to SHA-256 names under the supplied layout.
func (d descriptor) path(layout string) (string, error) {
	digest, ok := strings.CutPrefix(d.Digest, "sha256:")
	if !ok || len(digest) != 64 {
		return "", fmt.Errorf("expected SHA-256 blob digest")
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return "", fmt.Errorf("decode SHA-256 blob digest: %w", err)
	}
	return filepath.Join(layout, "blobs", "sha256", digest), nil
}

// decode reads a JSON blob from the same layout as its descriptor.
func (d descriptor) decode(layout string, out any) error {
	path, err := d.path(layout)
	if err != nil {
		return fmt.Errorf("resolve metadata: %w", err)
	}
	if err := readJSON(path, out); err != nil {
		return fmt.Errorf("decode blob %q: %w", d.Digest, err)
	}
	return nil
}

// readJSON decodes one local OCI metadata file.
func readJSON(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse %q: %w", path, err)
	}
	return nil
}
