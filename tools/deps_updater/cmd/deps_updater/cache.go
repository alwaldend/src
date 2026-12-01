package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// fetchCacheTTL bounds the age of a cached response from completion of its fetch.
const fetchCacheTTL = 24 * time.Hour

// fetchCache stores complete responses in a private namespace under the selected cache.
type fetchCache struct {
	// workspace anchors the fixed cache path in the caller's checkout.
	workspace string
	// directory contains only this publisher's cache records.
	directory string
	// prepared records successful initialization for this command invocation.
	prepared bool
	// client bounds and cancels individual public HTTP requests.
	client *http.Client
	// githubToken optionally authenticates requests to the GitHub API.
	githubToken string
	// now timestamps cache writes independently from the publication cutoff.
	now func() time.Time
}

// prepare creates the publisher namespace and prunes it once per invocation.
func (c *fetchCache) prepare(ctx context.Context, now time.Time) error {
	if c.prepared {
		return nil
	}
	workspace, err := filepath.EvalSymlinks(c.workspace)
	if err != nil {
		return fmt.Errorf("resolve cache workspace: %w", err)
	}
	dir, err := os.OpenRoot(workspace)
	if err != nil {
		return fmt.Errorf("open cache workspace: %w", err)
	}
	defer dir.Close()
	c.directory = workspace
	for _, part := range []string{"out", "deps_updater", "cache", "v1", "github-v1"} {
		c.directory = filepath.Join(c.directory, part)
		if err := dir.Mkdir(part, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("create cache directory %q: %w", c.directory, err)
		}
		info, err := dir.Lstat(part)
		if err != nil {
			return fmt.Errorf("inspect cache directory %q: %w", c.directory, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("cache directory %q must be a directory without symlinks", c.directory)
		}
		child, err := dir.OpenRoot(part)
		if err != nil {
			return fmt.Errorf("open cache directory %q: %w", c.directory, err)
		}
		defer child.Close()
		opened, err := child.Stat(".")
		if err != nil || !os.SameFile(info, opened) {
			return fmt.Errorf("cache directory %q changed during setup", c.directory)
		}
		dir = child
	}
	if err := withDirectoryLock(ctx, c.directory, func() error { return pruneCache(dir, now) }); err != nil {
		return fmt.Errorf("prune publisher cache: %w", err)
	}
	c.prepared = true
	return nil
}

// pruneCache removes only publisher records through the verified cache directory handle.
func pruneCache(dir *os.Root, now time.Time) error {
	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return fmt.Errorf("enumerate publisher cache: %w", err)
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		key := strings.TrimSuffix(strings.TrimSuffix(name, ".cache"), ".asset")
		_, hexErr := hex.DecodeString(key)
		if !(key != name && len(key) == 2*sha256.Size && hexErr == nil) && !strings.HasPrefix(name, ".fetch-") {
			continue
		}
		info, err := entry.Info()
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect cached file %q: %w", entry.Name(), err)
		}
		if now.Sub(info.ModTime()) >= fetchCacheTTL {
			if err := dir.Remove(entry.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove expired cache record %q: %w", entry.Name(), err)
			}
		}
	}
	return nil
}

// readCacheRecord reads a fresh response and verifies the record's stored content hash.
func readCacheRecord(path string, now time.Time, limit int64) ([]byte, time.Time) {
	entry, err := os.Lstat(path)
	if err != nil || !entry.Mode().IsRegular() {
		return nil, time.Time{}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, time.Time{}
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < sha256.Size || info.Size() > limit+sha256.Size {
		return nil, time.Time{}
	}
	age := now.Sub(info.ModTime())
	if age < 0 || age >= fetchCacheTTL {
		return nil, time.Time{}
	}
	record, err := io.ReadAll(io.LimitReader(f, limit+sha256.Size+1))
	if err != nil || int64(len(record)) != info.Size() {
		return nil, time.Time{}
	}
	hash := sha256.Sum256(record[sha256.Size:])
	if !bytes.Equal(record[:sha256.Size], hash[:]) {
		return nil, time.Time{}
	}
	return record[sha256.Size:], info.ModTime()
}

// writeCacheRecord installs a verified response atomically at its fetch timestamp.
func writeCacheRecord(path string, data []byte, fetched time.Time) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".fetch-")
	if err != nil {
		return fmt.Errorf("create cache record: %w", err)
	}
	defer os.Remove(temp.Name())
	digest := sha256.Sum256(data)
	_, err = temp.Write(digest[:])
	if err == nil {
		_, err = temp.Write(data)
	}
	if err := errors.Join(err, temp.Close()); err != nil {
		return fmt.Errorf("store cache response: %w", err)
	}
	if err := os.Chtimes(temp.Name(), fetched, fetched); err != nil {
		return fmt.Errorf("date cache response: %w", err)
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return fmt.Errorf("install cache record: %w", err)
	}
	return nil
}

// recordPath identifies a cached representation of one upstream request.
func (c *fetchCache) recordPath(key, accept string) string {
	return filepath.Join(c.directory, fmt.Sprintf("%x.cache", sha256.Sum256([]byte(accept+"\x00"+key))))
}

// fetch validates the response and returns its original fetch time, including on a cache hit.
func (c *fetchCache) fetch(ctx context.Context, address, key, accept string, limit int64, validate func([]byte) error) (time.Time, error) {
	if err := c.prepare(ctx, c.now()); err != nil {
		return time.Time{}, fmt.Errorf("prepare fetch cache: %w", err)
	}
	path := c.recordPath(key, accept)
	if data, fetched := readCacheRecord(path, c.now(), limit); !fetched.IsZero() && validate(data) == nil {
		return fetched, nil
	}
	resp, err := c.request(ctx, address, accept)
	if err != nil {
		return time.Time{}, fmt.Errorf("obtain cache entry: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return time.Time{}, fmt.Errorf("read %q: %w", address, err)
	}
	if int64(len(data)) > limit {
		return time.Time{}, fmt.Errorf("response to %q exceeds %d bytes", address, limit)
	}
	if err := validate(data); err != nil {
		return time.Time{}, fmt.Errorf("validate %q: %w", address, err)
	}
	fetched := c.now()
	if err := withDirectoryLock(ctx, c.directory, func() error { return writeCacheRecord(path, data, fetched) }); err != nil {
		return time.Time{}, fmt.Errorf("cache %q: %w", address, err)
	}
	return fetched, nil
}

// request opens a public upstream response and attaches optional credentials only to GitHub API calls.
func (c *fetchCache) request(ctx context.Context, address, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("prepare publisher request %q: %w", address, err)
	}
	req.Header.Set("User-Agent", "deps_updater")
	req.Header.Set("Accept", accept)
	client := *c.client
	if req.URL.Scheme == "https" && req.URL.Host == "api.github.com" && c.githubToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.githubToken)
		client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
			if next.URL.Host != "api.github.com" || next.URL.Scheme != "https" {
				next.Header.Del("Authorization")
			}
			if len(via) >= 10 {
				return fmt.Errorf("exceeded publisher redirect limit")
			}
			return nil
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		// Redirects can contain signed download parameters. Retain the cause and report the public origin URL only.
		var requestError *url.Error
		if errors.As(err, &requestError) {
			err = requestError.Err
		}
		return nil, fmt.Errorf("fetch %q: %w", address, err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests || (resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0") {
			return nil, fmt.Errorf("GitHub rate limit reached fetching %q (HTTP %d, reset epoch %s)", address, resp.StatusCode, resp.Header.Get("X-RateLimit-Reset"))
		}
		return nil, fmt.Errorf("fetch %q: HTTP %s", address, resp.Status)
	}
	return resp, nil
}

// maxAssetSize is GitHub's per-release-asset size limit, in bytes.
const maxAssetSize int64 = 2 << 30

// validCachedAsset hashes a fresh raw asset before exposing its path to a consumer.
func validCachedAsset(path string, expected []byte, now time.Time) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxAssetSize {
		return false
	}
	age := now.Sub(info.ModTime())
	if age < 0 || age >= fetchCacheTTL {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	digest := sha256.New()
	size, err := io.Copy(digest, io.LimitReader(file, maxAssetSize+1))
	return err == nil && size == info.Size() && bytes.Equal(digest.Sum(nil), expected)
}

// fetchAsset streams a release asset into a temporary file and publishes it only after verification.
func (c *fetchCache) fetchAsset(ctx context.Context, address string, expected []byte) (string, error) {
	if err := c.prepare(ctx, c.now()); err != nil {
		return "", fmt.Errorf("prepare asset cache: %w", err)
	}
	path := filepath.Join(c.directory, fmt.Sprintf("%x.asset", expected))
	if validCachedAsset(path, expected, c.now()) {
		return path, nil
	}
	resp, err := c.request(ctx, address, "application/octet-stream")
	if err != nil {
		return "", fmt.Errorf("download release asset: %w", err)
	}
	defer resp.Body.Close()
	if resp.ContentLength > maxAssetSize {
		return "", fmt.Errorf("release asset %q exceeds %d bytes", address, maxAssetSize)
	}
	temp, err := os.CreateTemp(c.directory, ".fetch-")
	if err != nil {
		return "", fmt.Errorf("create temporary asset: %w", err)
	}
	defer os.Remove(temp.Name())
	digest := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(temp, digest), io.LimitReader(resp.Body, maxAssetSize+1))
	if err := errors.Join(copyErr, temp.Close()); err != nil {
		return "", fmt.Errorf("store release asset %q: %w", address, err)
	}
	if size > maxAssetSize || !bytes.Equal(digest.Sum(nil), expected) {
		return "", fmt.Errorf("size limit or SHA-256 mismatch for release asset %q", address)
	}
	fetched := c.now()
	if err := withDirectoryLock(ctx, c.directory, func() error {
		if err := os.Chtimes(temp.Name(), fetched, fetched); err != nil {
			return fmt.Errorf("date downloaded asset: %w", err)
		}
		if err := os.Rename(temp.Name(), path); err != nil {
			return fmt.Errorf("install downloaded asset: %w", err)
		}
		return nil
	}); err != nil {
		return "", fmt.Errorf("publish verified release asset %q: %w", address, err)
	}
	return path, nil
}
