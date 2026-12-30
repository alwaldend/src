package talos

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/goccy/go-yaml"
)

// ServeImages serves the desktop image cache on the loopback port of the guest's mirror.
// The launcher cancels the command when the guest exits.
func ServeImages(ctx context.Context, session, cache string) error {
	files, err := runfiles.New()
	if err != nil {
		return fmt.Errorf("locate image cache tools: %w", err)
	}
	client, err := files.Rlocation(talosctlRunfile)
	if err != nil {
		return fmt.Errorf("resolve talosctl: %w", err)
	}
	registries, err := os.ReadDir(filepath.Join(cache, "manifests"))
	if err != nil {
		return fmt.Errorf("list cached registries: %w", err)
	}
	if len(registries) != 1 {
		return errors.New("expected one registry in the desktop image cache")
	}
	name := registries[0].Name()
	data, err := os.ReadFile(filepath.Join(session, "seed", "user-data"))
	if err != nil {
		return fmt.Errorf("read desktop seed: %w", err)
	}
	port, err := mirrorPort(data, name)
	if err != nil {
		return fmt.Errorf("locate desktop image mirror: %w", err)
	}
	cmd := exec.CommandContext(ctx, client, "image", "cache-serve",
		"--address", net.JoinHostPort("127.0.0.1", port),
		"--image-cache-path", cache, "--mirror", name)
	// talosctl writes a suggested host-side patch in its working directory.
	cmd.Dir = session
	cmd.Env = append(os.Environ(), files.Env()...)
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil
	}
	if err != nil {
		return fmt.Errorf("serve desktop images on loopback port %s: %w", port, err)
	}
	return errors.New("desktop image server exited while QEMU was running")
}

// mirrorPort finds the cache's mirror in the final, ordered Talos configuration.
// Decoder errors can contain private seed data and must stay out of diagnostics.
func mirrorPort(data []byte, name string) (string, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc struct {
			// Kind selects the Talos document type.
			Kind string `yaml:"kind"`
			// Name is the registry being mirrored.
			Name string `yaml:"name"`
			// SkipFallback confines pulls to the local cache.
			SkipFallback bool `yaml:"skipFallback"`
			// Endpoints lists the mirror URLs visible inside QEMU.
			Endpoints []struct {
				// URL points at the guest network's host loopback alias.
				URL string `yaml:"url"`
			} `yaml:"endpoints"`
		}
		if err := decoder.Decode(&doc); errors.Is(err, io.EOF) {
			return "", errors.New("missing mirror for the cached registry")
		} else if err != nil {
			return "", errors.New("invalid Talos seed")
		}
		if doc.Kind != "RegistryMirrorConfig" || doc.Name != name {
			continue
		}
		if len(doc.Endpoints) != 1 || !doc.SkipFallback {
			return "", errors.New("expected one local endpoint with fallback disabled")
		}
		endpoint, err := url.Parse(doc.Endpoints[0].URL)
		if err != nil || endpoint.Hostname() != "10.0.2.2" || endpoint.Port() == "" || endpoint.Scheme != "http" {
			return "", errors.New("expected an HTTP mirror on the QEMU host alias with a port")
		}
		return endpoint.Port(), nil
	}
}
