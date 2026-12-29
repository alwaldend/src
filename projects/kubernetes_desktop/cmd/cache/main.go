package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

// main takes the OCI layout and development reference file for each image.
func main() {
	cmd := &cobra.Command{
		Use:          "cache OUTPUT LAYOUT REFERENCE [LAYOUT REFERENCE]...",
		Args:         cobra.MinimumNArgs(3),
		SilenceUsage: true,
		RunE: func(_ *cobra.Command, args []string) error {
			if err := build(args[0], args[1:]); err != nil {
				return fmt.Errorf("prepare desktop image cache: %w", err)
			}
			return nil
		},
	}
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// imageRef accepts local registry/repository:tag names safe in paths and YAML.
var imageRef = regexp.MustCompile(`^([a-z0-9][a-z0-9.-]*/[a-z0-9][a-z0-9._-]*):([a-zA-Z0-9_][a-zA-Z0-9._-]*)$`)

// build writes one Kustomize pin per repository and one copy of each unique blob.
func build(cache string, pairs []string) error {
	if len(pairs)%2 != 0 {
		return errors.New("each image layout needs a reference file")
	}
	if err := os.MkdirAll(filepath.Join(cache, "blob"), 0o755); err != nil {
		return fmt.Errorf("create blob directory: %w", err)
	}
	var overlay strings.Builder
	var registry string
	seen := make(map[string]bool, len(pairs)/2)
	overlay.WriteString("apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources: [dev]\nimages:\n")
	for i := 0; i < len(pairs); i += 2 {
		ref, err := os.ReadFile(pairs[i+1])
		if err != nil {
			return fmt.Errorf("read image reference: %w", err)
		}
		match := imageRef.FindStringSubmatch(strings.TrimSpace(string(ref)))
		if match == nil {
			return fmt.Errorf("invalid desktop image reference in %q", pairs[i+1])
		}
		repo, tag := match[1], match[2]
		host, _, _ := strings.Cut(repo, "/")
		if registry != "" && registry != host {
			return errors.New("desktop images must share one guest registry")
		}
		registry = host
		// Kustomize matches images by repository even if their tags differ.
		if seen[repo] {
			return fmt.Errorf("duplicate image repository: %s", repo)
		}
		seen[repo] = true
		digest, err := addImage(cache, pairs[i], repo, tag)
		if err != nil {
			return fmt.Errorf("cache %s:%s: %w", repo, tag, err)
		}
		fmt.Fprintf(&overlay, "  - name: %s\n    digest: %s\n", repo, digest)
	}
	if err := os.WriteFile(filepath.Join(cache, "kustomization.yaml"), []byte(overlay.String()), 0o644); err != nil {
		return fmt.Errorf("write image pins: %w", err)
	}
	return nil
}

// descriptor names a blob in a rules_oci image layout.
type descriptor struct {
	// Digest identifies the manifest, config or layer.
	Digest string
}

// sha256Digest restricts descriptor paths to a single content-addressed file.
var sha256Digest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// addImage publishes the exact manifest under the tag and its OCI digest.
func addImage(cache, layout, repo, tag string) (string, error) {
	index, err := os.ReadFile(filepath.Join(layout, "index.json"))
	if err != nil {
		return "", fmt.Errorf("read OCI index: %w", err)
	}
	var image struct {
		// Manifests must contain exactly one single-platform image.
		Manifests []descriptor
	}
	if err := json.Unmarshal(index, &image); err != nil {
		return "", fmt.Errorf("decode OCI index: %w", err)
	}
	if len(image.Manifests) != 1 || !sha256Digest.MatchString(image.Manifests[0].Digest) {
		return "", errors.New("expected one SHA-256 manifest")
	}
	digest := image.Manifests[0].Digest
	blobs := filepath.Join(layout, "blobs", "sha256")
	data, err := os.ReadFile(filepath.Join(blobs, strings.TrimPrefix(digest, "sha256:")))
	if err != nil {
		return "", fmt.Errorf("read manifest: %w", err)
	}
	var manifest struct {
		// Config points to the image configuration.
		Config descriptor
		// Layers are the filesystem blobs the guest needs to pull.
		Layers []descriptor
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", fmt.Errorf("decode manifest: %w", err)
	}
	dir := filepath.Join(cache, "manifests", repo)
	for kind, key := range map[string]string{"reference": tag, "digest": strings.Replace(digest, ":", "-", 1)} {
		if err := os.MkdirAll(filepath.Join(dir, kind), 0o755); err != nil {
			return "", fmt.Errorf("create %s directory: %w", kind, err)
		}
		if err := os.WriteFile(filepath.Join(dir, kind, key), data, 0o644); err != nil {
			return "", fmt.Errorf("write manifest by %s: %w", kind, err)
		}
	}
	for _, blob := range append(manifest.Layers, manifest.Config) {
		if err := copyBlob(cache, blobs, blob.Digest); err != nil {
			return "", fmt.Errorf("copy blob %q: %w", blob.Digest, err)
		}
	}
	return digest, nil
}

// copyBlob follows layout symlinks so the served cache stands alone.
func copyBlob(cache, blobs, digest string) error {
	if !sha256Digest.MatchString(digest) {
		return errors.New("expected a SHA-256 blob")
	}
	src, err := os.Open(filepath.Join(blobs, strings.TrimPrefix(digest, "sha256:")))
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer src.Close()
	path := filepath.Join(cache, "blob", strings.Replace(digest, ":", "-", 1))
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	_, err = io.Copy(dst, src)
	if err := errors.Join(err, dst.Close()); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}
