package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFixture creates a file in a temporary OCI layout.
func writeFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// fixture pairs a single-platform image with its Kustomize reference.
// The shared layer symlink models the output produced by rules_oci.
func fixture(t *testing.T, ref string) ([]string, string, string) {
	t.Helper()
	root := t.TempDir()
	blobs := filepath.Join(root, "blobs", "sha256")
	if err := os.MkdirAll(blobs, 0o755); err != nil {
		t.Fatal(err)
	}
	layer := fmt.Sprintf("%x", sha256.Sum256([]byte("shared")))
	source := filepath.Join(t.TempDir(), "layer")
	writeFixture(t, source, "shared")
	if err := os.Symlink(source, filepath.Join(blobs, layer)); err != nil {
		t.Fatal(err)
	}
	config := fmt.Sprintf("%x", sha256.Sum256([]byte(ref)))
	writeFixture(t, filepath.Join(blobs, config), ref)
	manifest := fmt.Sprintf(`{"config":{"digest":"sha256:%s"},"layers":[{"digest":"sha256:%s"}]}`, config, layer)
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(manifest)))
	writeFixture(t, filepath.Join(blobs, digest), manifest)
	writeFixture(t, filepath.Join(root, "index.json"), `{"manifests":[{"digest":"sha256:`+digest+`"}]}`)
	reference := filepath.Join(root, "reference.txt")
	writeFixture(t, reference, ref+"\n")
	return []string{root, reference}, digest, manifest
}

// TestCache verifies that the Kustomize digest and both Talos lookups agree.
func TestCache(t *testing.T) {
	cache := t.TempDir()
	first, digest, manifest := fixture(t, "test.invalid/editor:edge")
	second, other, _ := fixture(t, "test.invalid/paint:current")
	if err := build(cache, append(first, second...)); err != nil {
		t.Fatal(err)
	}
	for _, location := range []string{"reference/edge", "digest/sha256-" + digest} {
		got, err := os.ReadFile(filepath.Join(cache, "manifests/test.invalid/editor", location))
		if err != nil || string(got) != manifest {
			t.Fatalf("incorrect %s: %q, %v", location, got, err)
		}
	}
	overlay, err := os.ReadFile(filepath.Join(cache, "kustomization.yaml"))
	if err != nil || !strings.Contains(string(overlay), "name: test.invalid/editor\n    digest: sha256:"+digest) ||
		!strings.Contains(string(overlay), "name: test.invalid/paint\n    digest: sha256:"+other) {
		t.Fatalf("incorrect image pins: %s, %v", overlay, err)
	}
	entries, err := os.ReadDir(filepath.Join(cache, "blob"))
	if err != nil || len(entries) != 3 {
		t.Fatalf("expected two configs and one shared layer, got %d entries: %v", len(entries), err)
	}
	for _, item := range entries {
		data, err := os.ReadFile(filepath.Join(cache, "blob", item.Name()))
		if err != nil || !item.Type().IsRegular() || fmt.Sprintf("sha256-%x", sha256.Sum256(data)) != item.Name() {
			t.Errorf("expected a standalone content-addressed blob %q: %v", item.Name(), err)
		}
	}
}

// TestInvalidReferences rejects ambiguous Kustomize pins, a second registry
// unsupported by the guest mirror, and unsafe paths in the served cache.
func TestInvalidReferences(t *testing.T) {
	first, _, _ := fixture(t, "test.invalid/app:edge")
	for _, ref := range []string{"test.invalid/app:current", "second.invalid/other:edge", "test.invalid/..:edge"} {
		second, _, _ := fixture(t, ref)
		if err := build(t.TempDir(), append(first, second...)); err == nil {
			t.Errorf("accepted incompatible reference %q", ref)
		}
	}
}

// TestInvalidLayout prevents reading outside the supplied OCI layout.
func TestInvalidLayout(t *testing.T) {
	input, _, _ := fixture(t, "test.invalid/app:dev")
	for _, index := range []string{`{"manifests":[]}`, `{"manifests":[{"digest":"sha256:../layer"}]}`} {
		writeFixture(t, filepath.Join(input[0], "index.json"), index)
		if err := build(t.TempDir(), input); err == nil {
			t.Errorf("accepted invalid index %s", index)
		}
	}
}
