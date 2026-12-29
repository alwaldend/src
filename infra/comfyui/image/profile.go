package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// catalog is the image's public deployment configuration.
type catalog struct {
	// Workspace holds per-instance data and downloaded weights.
	Workspace string `json:"workspace_directory"`
	// Port is the loopback ComfyUI listener.
	Port int `json:"port"`
	// Profiles contains the generated installations keyed by model profile.
	Profiles map[string]profile `json:"model_profiles"`
}

// profile decodes only the installation plan shared with the rental root.
type profile struct {
	// Installation contains the resolved assets and service options.
	Installation installation `json:"installation"`
}

// installation is resolved at build time, never supplied by the rental caller.
type installation struct {
	// Args restricts the server to loopback, offline use and selected modules.
	Args []string
	// Models lists only this profile's publisher downloads.
	Models []model
	// Nodes names the allowed custom node directories.
	Nodes []string
	// Required lists node classes checked before exposing HTTPS.
	Required []string
	// Links maps local module paths to packaged sources.
	Links map[string]string
	// Workflows lists paths relative to the packaged workflow catalog.
	Workflows []string
	// Openposes selects paired pose inputs.
	Openposes bool
	// Python enables the isolated locked wheel tree.
	Python bool
	// Interpolation requires the packaged Vulkan interpolation tool.
	Interpolation bool
	// Gated requires a publisher read token.
	Gated bool
}

// model describes a pinned publisher file and its relative destination.
type model struct {
	// URL points to an immutable Hugging Face revision.
	URL string
	// Path is beneath the native models directory.
	Path string
	// SHA256 additionally authenticates files with published digests.
	SHA256 string
}

// readCatalog loads the image-owned configuration before accepting a profile.
func readCatalog(assets string) (catalog, error) {
	var cfg catalog
	data, err := os.ReadFile(filepath.Join(assets, "config.json"))
	if err != nil {
		return cfg, fmt.Errorf("read worker configuration: %w", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("decode worker configuration: %w", err)
	}
	if !filepath.IsAbs(cfg.Workspace) || filepath.Clean(cfg.Workspace) != cfg.Workspace || cfg.Workspace == "/" || cfg.Port < 1024 || cfg.Port > 65535 {
		return cfg, errors.New("invalid ComfyUI workspace or port")
	}
	return cfg, nil
}

// stage links immutable node code and seeds editable files only on first use.
func stage(assets, work string, p installation) error {
	for dest, src := range p.Links {
		path, target := filepath.Join(work, dest), filepath.Join(assets, src)
		if _, err := os.Stat(target); err != nil {
			return fmt.Errorf("check node %s: %w", src, err)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("create node directory: %w", err)
		}
		if existing, err := os.Readlink(path); err == nil && existing == target {
			continue
		}
		if err := os.Symlink(target, path); err != nil {
			return fmt.Errorf("link node %s: %w", dest, err)
		}
	}
	for _, src := range p.Workflows {
		if err := seed(filepath.Join(assets, "workflows", src), filepath.Join(work, "user/default/workflows", filepath.Base(src))); err != nil {
			return fmt.Errorf("seed workflow %s: %w", src, err)
		}
	}
	if p.Openposes {
		poses := filepath.Join(assets, "poses")
		err := fs.WalkDir(os.DirFS(poses), ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf("visit pose %s: %w", path, err)
			}
			if d.IsDir() {
				return nil
			}
			if err := seed(filepath.Join(poses, path), filepath.Join(work, "input", path)); err != nil {
				return fmt.Errorf("seed pose %s: %w", path, err)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("install pose references: %w", err)
		}
	}
	return nil
}

// seed publishes a complete private copy without replacing an edited workflow or upload.
func seed(source, dest string) (result error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read %s: %w", source, err)
	}
	if _, err := os.Lstat(dest); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect %s: %w", dest, err)
	}
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create asset directory: %w", err)
	}
	f, err := os.CreateTemp(dir, ".seed-*")
	if err != nil {
		return fmt.Errorf("stage %s: %w", dest, err)
	}
	defer func() {
		if err := os.Remove(f.Name()); err != nil {
			result = errors.Join(result, fmt.Errorf("remove staged asset: %w", err))
		}
	}()
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return fmt.Errorf("write %s: %w", dest, err)
	}
	// A user or another worker may have created dest while the copy was in progress.
	if err := os.Link(f.Name(), dest); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("install %s: %w", dest, err)
	}
	return nil
}

// validate rejects unpinned locations and paths outside native model directories.
func (m model) validate() error {
	if !regexp.MustCompile(`^https://huggingface[.]co/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+/resolve/[0-9a-f]{40}/[^?#[:space:]]+$`).MatchString(m.URL) ||
		!regexp.MustCompile(`^models/[A-Za-z0-9_-]+/[a-zA-Z0-9][a-zA-Z0-9._-]*[.]safetensors$`).MatchString(m.Path) ||
		(m.SHA256 != "" && !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(m.SHA256)) {
		return fmt.Errorf("invalid model or publisher pin for %q", m.Path)
	}
	return nil
}

// redirect never forwards a publisher credential, even within the same domain.
func redirect(req *http.Request, via []*http.Request) error {
	req.Header.Del("Authorization")
	if len(via) >= 10 || req.URL.Scheme != "https" {
		return errors.New("unsafe publisher redirect")
	}
	return nil
}

// download streams to the destination filesystem and atomically installs a complete file.
func download(ctx context.Context, client *http.Client, root string, m model, token string) error {
	path := filepath.Join(root, m.Path)
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		if m.SHA256 == "" {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open cached model: %w", err)
		}
		digest := sha256.New()
		_, readErr := io.Copy(digest, f)
		if err := errors.Join(readErr, f.Close()); err != nil {
			return fmt.Errorf("read cached model: %w", err)
		}
		if hex.EncodeToString(digest.Sum(nil)) == m.SHA256 {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create model directory: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err != nil {
		return errors.New("invalid model request")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		// Transport errors can include the publisher's temporary signed URL.
		return errors.New("publisher connection failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return fmt.Errorf("unexpected publisher response (HTTP %d)", resp.StatusCode)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".download-*")
	if err != nil {
		return fmt.Errorf("create temporary weights: %w", err)
	}
	defer os.Remove(f.Name())
	digest := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, digest), resp.Body)
	if err := errors.Join(copyErr, f.Close()); err != nil {
		return fmt.Errorf("write weights: %w", err)
	}
	if n == 0 || (m.SHA256 != "" && hex.EncodeToString(digest.Sum(nil)) != m.SHA256) {
		return errors.New("empty or corrupt model download")
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("install weights: %w", err)
	}
	return nil
}
