package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"
)

const maxIndexBytes = 32 << 20

// apkFile is the file descriptor authenticated by the repository index.
type apkFile struct {
	Name   string
	SHA256 string
	Size   int64
}

// apkRelease identifies the APK and its Android version and signer.
type apkRelease struct {
	File     apkFile
	Manifest struct {
		VersionCode int64
		Signer      struct{ SHA256 []string }
	}
}

// repositoryIndex contains the release fields used to select and verify APKs.
type repositoryIndex struct {
	Packages map[string]struct{ Versions map[string]apkRelease }
}

// stagedApp records the expected APKs and identifies the local replacement, if any.
type stagedApp struct {
	digests     []string
	replacement string
}

// publishedIndex holds the signed snapshot used for this repository update.
type publishedIndex struct {
	base   *url.URL
	client *http.Client
	digest string
	data   []byte
	index  repositoryIndex
}

// readDownload opens a file under the selected HTTPS repository.
func (p *publishedIndex) readDownload(ctx context.Context, name string) (io.ReadCloser, error) {
	target := p.base.JoinPath(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request for %q: %w", name, err)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %q: %w", name, err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("download %q: HTTP %d", name, resp.StatusCode)
	}
	return resp.Body, nil
}

// readIndexFile downloads a bounded JSON index or signed entry point.
func (p *publishedIndex) readIndexFile(ctx context.Context, name string) ([]byte, error) {
	body, err := p.readDownload(ctx, name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	data, err := io.ReadAll(io.LimitReader(body, maxIndexBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", name, err)
	}
	if len(data) > maxIndexBytes {
		return nil, fmt.Errorf("%q exceeds the maximum index size", name)
	}
	return data, nil
}

// fetchPublishedIndex verifies the entry JAR against the injected repository key before reading its index.
func fetchPublishedIndex(ctx context.Context, staging, address, jarsigner string) (*publishedIndex, error) {
	base, err := url.Parse(address)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" ||
		base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("previous repository must be an HTTPS URL without credentials, query, or fragment")
	}
	keystore, alias := os.Getenv("FDROID_REPO_KEYSTORE"), os.Getenv("FDROID_REPO_KEY_ALIAS")
	if jarsigner == "" || keystore == "" || alias == "" || os.Getenv("FDROID_REPO_KEY_PASSWORD") == "" {
		return nil, errors.New("deployed index verification requires the repository key and JDK jarsigner")
	}
	previous := &publishedIndex{base: base, client: &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
	entry, err := previous.readIndexFile(ctx, "entry.jar")
	if err != nil {
		return nil, err
	}
	entryPath := filepath.Join(staging, "previous-entry.jar")
	if err := os.WriteFile(entryPath, entry, 0o600); err != nil {
		return nil, fmt.Errorf("stage deployed entry point: %w", err)
	}
	verify := exec.CommandContext(ctx, jarsigner, "-verify", "-strict", "-keystore", keystore,
		"-storepass:env", "FDROID_REPO_KEY_PASSWORD", entryPath, alias)
	if output, err := verify.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("verify deployed entry.jar with the repository signer: %w: %s", err, strings.TrimSpace(string(output)))
	}
	jar, err := zip.OpenReader(entryPath)
	if err != nil {
		return nil, fmt.Errorf("open verified entry.jar: %w", err)
	}
	defer func() { _ = jar.Close() }()
	file, err := jar.Open("entry.json")
	if err != nil {
		return nil, fmt.Errorf("open verified entry.json: %w", err)
	}
	defer func() { _ = file.Close() }()
	var manifest struct{ Index apkFile }
	if err := json.NewDecoder(io.LimitReader(file, maxIndexBytes)).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decode verified entry.json: %w", err)
	}
	if manifest.Index.Name != "/index-v2.json" {
		return nil, fmt.Errorf("entry.json names an unsupported index %q", manifest.Index.Name)
	}
	previous.data, err = previous.readIndexFile(ctx, "index-v2.json")
	if err != nil {
		return nil, err
	}
	previous.digest = fmt.Sprintf("%x", sha256.Sum256(previous.data))
	if previous.digest != manifest.Index.SHA256 {
		return nil, errors.New("deployed index SHA-256 does not match verified entry.jar")
	}
	if err := json.Unmarshal(previous.data, &previous.index); err != nil {
		return nil, fmt.Errorf("decode deployed index: %w", err)
	}
	return previous, nil
}

// stageAPKs copies selected local APKs and preserves the indexed versions of each unchanged app.
func stageAPKs(ctx context.Context, repo string, apps map[string]string, previous *publishedIndex) (map[string]stagedApp, error) {
	expected := make(map[string]stagedApp, len(apps))
	for app, local := range apps {
		var published map[string]apkRelease
		if previous != nil {
			published = previous.index.Packages[app].Versions
		}
		var selected stagedApp
		if local != "" {
			info, err := os.Stat(local)
			if err != nil {
				return nil, fmt.Errorf("inspect local APK %q: %w", local, err)
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("local APK %q is not a regular file", local)
			}
			digest, err := copyFile(local, filepath.Join(repo, app+".apk"), 0o644)
			if err != nil {
				return nil, err
			}
			selected.replacement = digest
			selected.digests = []string{digest}
			if _, alreadyPublished := published[digest]; !alreadyPublished {
				expected[app] = selected
				continue
			}
		}
		if len(published) == 0 {
			return nil, fmt.Errorf("require a local APK for %q because it has no deployed release to reuse", app)
		}
		for digest, release := range published {
			if digest != release.File.SHA256 {
				return nil, fmt.Errorf("inconsistent deployed SHA-256 for %q", app)
			}
			if digest == selected.replacement {
				continue
			}
			if err := previous.stageAPK(ctx, repo, release.File); err != nil {
				return nil, fmt.Errorf("reuse deployed APK for %q: %w", app, err)
			}
			selected.digests = append(selected.digests, digest)
		}
		expected[app] = selected
	}
	return expected, nil
}

// stageAPK reads exactly the bytes authenticated by the deployed index.
func (p *publishedIndex) stageAPK(ctx context.Context, repo string, file apkFile) error {
	name := strings.TrimPrefix(file.Name, "/")
	if !strings.HasSuffix(name, ".apk") || strings.ContainsAny(name, "/\\") || file.Size <= 0 || file.Size == 1<<63-1 {
		return fmt.Errorf("invalid deployed APK descriptor for %q", file.Name)
	}
	body, err := p.readDownload(ctx, name)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	staged, err := os.OpenFile(filepath.Join(repo, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("create staged APK %q: %w", name, err)
	}
	hash := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(staged, hash), io.LimitReader(body, file.Size+1))
	if err := errors.Join(copyErr, staged.Close()); err != nil {
		return fmt.Errorf("stage APK %q: %w", name, err)
	}
	if size != file.Size || hex.EncodeToString(hash.Sum(nil)) != file.SHA256 {
		return fmt.Errorf("published APK %q does not match the signed size and SHA-256", name)
	}
	return nil
}

// verifyRepository requires that the generator indexed exactly the selected package names and APK hashes.
func verifyRepository(repo string, expected map[string]stagedApp, previous *publishedIndex) (bool, error) {
	entry, err := os.Stat(filepath.Join(repo, "entry.jar"))
	if err != nil {
		return false, fmt.Errorf("inspect signed entry.jar: %w", err)
	}
	if entry.Size() == 0 {
		return false, errors.New("signed entry.jar is empty")
	}
	data, err := os.ReadFile(filepath.Join(repo, "index-v2.json"))
	if err != nil {
		return false, fmt.Errorf("read generated index: %w", err)
	}
	var index repositoryIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return false, fmt.Errorf("decode generated index: %w", err)
	}
	if len(index.Packages) != len(expected) {
		return false, errors.New("generated index does not match the repository app targets")
	}
	for app, selected := range expected {
		versions := index.Packages[app].Versions
		if len(versions) != len(selected.digests) {
			return false, fmt.Errorf("generated index does not match supplied APK count for %q", app)
		}
		for _, digest := range selected.digests {
			release, found := versions[digest]
			if !found || release.File.SHA256 != digest {
				return false, fmt.Errorf("generated index does not match supplied APK %s for %q", digest, app)
			}
			if release.Manifest.VersionCode < 1 || len(release.Manifest.Signer.SHA256) == 0 {
				return false, fmt.Errorf("generated index has an invalid Android version or signer for %q", app)
			}
			if previous != nil && digest == selected.replacement {
				if err := checkUpdate(app, digest, release, previous.index.Packages[app].Versions); err != nil {
					return false, err
				}
			}
		}
	}
	if previous == nil {
		return false, nil
	}
	return sameIndex(previous.data, data)
}

// checkUpdate protects existing Android installs against downgrades, code reuse, and key changes.
func checkUpdate(app, digest string, candidate apkRelease, previous map[string]apkRelease) error {
	for hash, installed := range previous {
		if candidate.Manifest.VersionCode < installed.Manifest.VersionCode {
			return fmt.Errorf("cannot downgrade %q from version code %d to %d", app, installed.Manifest.VersionCode, candidate.Manifest.VersionCode)
		}
		if candidate.Manifest.VersionCode == installed.Manifest.VersionCode && digest != hash {
			return fmt.Errorf("version code %d for %q already identifies a different APK", candidate.Manifest.VersionCode, app)
		}
		if !slices.Equal(candidate.Manifest.Signer.SHA256, installed.Manifest.Signer.SHA256) {
			return fmt.Errorf("local APK changes the deployed signing identity for %q", app)
		}
	}
	return nil
}

// sameIndex ignores generation timestamps while comparing repository metadata and APK contents.
func sameIndex(previous, generated []byte) (bool, error) {
	type indexState struct {
		Repo     map[string]any
		Packages map[string]struct {
			Metadata map[string]any
			Versions map[string]map[string]any
		}
	}
	var states [2]indexState
	for i, data := range [][]byte{previous, generated} {
		if err := json.Unmarshal(data, &states[i]); err != nil {
			return false, fmt.Errorf("decode index for comparison: %w", err)
		}
		delete(states[i].Repo, "timestamp")
		for _, app := range states[i].Packages {
			delete(app.Metadata, "added")
			delete(app.Metadata, "lastUpdated")
			for _, version := range app.Versions {
				delete(version, "added")
			}
		}
	}
	return reflect.DeepEqual(states[0], states[1]), nil
}
