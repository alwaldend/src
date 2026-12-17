// Package talos_nocloud_test checks the installer against its publication inventory.
package talos_nocloud_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// TestInstaller verifies that the pinned manifest contains the intended Talos release.
func TestInstaller(t *testing.T) {
	layout, err := runfiles.Rlocation(os.Getenv("OCI_LAYOUT"))
	if err != nil {
		t.Fatal(err)
	}
	inventory, err := runfiles.Rlocation(os.Getenv("INVENTORY"))
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string, dst any) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, dst); err != nil {
			t.Fatal(err)
		}
		return data
	}
	var pins struct {
		Images []struct{ Tag, Digest string }
	}
	read(inventory, &pins)
	var index struct{ Manifests []struct{ Digest string } }
	read(filepath.Join(layout, "index.json"), &index)
	if len(pins.Images) != 1 || len(index.Manifests) != 1 || index.Manifests[0].Digest != pins.Images[0].Digest {
		t.Fatal("installer manifest differs from images.json")
	}
	blob := func(digest string, dst any) {
		t.Helper()
		data := read(filepath.Join(layout, "blobs", "sha256", strings.TrimPrefix(digest, "sha256:")), dst)
		if fmt.Sprintf("sha256:%x", sha256.Sum256(data)) != digest {
			t.Fatalf("invalid blob %s", digest)
		}
	}
	var manifest struct{ Config struct{ Digest string } }
	blob(index.Manifests[0].Digest, &manifest)
	var config struct {
		Architecture, OS string
		Config           struct {
			Labels     map[string]string
			Entrypoint []string
		}
	}
	blob(manifest.Config.Digest, &config)
	if config.Architecture != "amd64" || config.OS != "linux" || config.Config.Labels["alpha.talos.dev/version"] != pins.Images[0].Tag || len(config.Config.Entrypoint) != 1 || config.Config.Entrypoint[0] != "/bin/installer" {
		t.Fatal("unexpected installer architecture, version or entrypoint")
	}
}
