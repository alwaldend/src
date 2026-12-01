package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

// githubPublisher discovers GitHub releases and verifies their selected assets.
type githubPublisher struct {
	// apiBase locates the GitHub REST API.
	apiBase string
	// fetchCache retains completed requests across both updater commands.
	fetchCache
}

// newGitHubPublisher constructs the release client shared across supported binary owners.
func newGitHubPublisher(workspace string) *githubPublisher {
	return &githubPublisher{
		apiBase: "https://api.github.com",
		fetchCache: fetchCache{
			workspace:   workspace,
			client:      &http.Client{Timeout: 15 * time.Minute},
			githubToken: os.Getenv("GITHUB_TOKEN"),
			now:         time.Now,
		},
	}
}

// githubRelease carries publisher metadata supplied by both GitHub release endpoints.
type githubRelease struct {
	// TagName identifies the exact upstream release.
	TagName string `json:"tag_name"`
	// PublishedAt is the public release time.
	PublishedAt time.Time `json:"published_at"`
	// Draft excludes unpublished releases.
	Draft bool `json:"draft"`
	// Prerelease identifies publisher-declared preview releases.
	Prerelease bool `json:"prerelease"`
	// Assets lists the uploads attached to this release.
	Assets []githubAsset `json:"assets"`
}

// githubAsset records the name, availability, and age of one upstream file.
type githubAsset struct {
	// ID identifies the immutable asset upload when no digest is published.
	ID int64 `json:"id"`
	// Digest binds the dated GitHub metadata to the downloaded bytes.
	Digest string `json:"digest"`
	// Name is the unescaped asset filename.
	Name string `json:"name"`
	// State must indicate a completed upload.
	State string `json:"state"`
	// CreatedAt dates the creation of the selected asset.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt additionally covers later changes to the uploaded asset.
	UpdatedAt time.Time `json:"updated_at"`
}

// selectedRelease is a complete, age-eligible set of assets for one requested release.
type selectedRelease struct {
	// repo identifies the owner and repository in the original lock.
	repo string
	// tag is the upstream tag, retaining its spelling and prefix.
	tag string
	// sums is the name of the publisher checksum list when one is available.
	sums string
	// version is the exact stable version without its tag prefix.
	version string
	// publishedAt is the latest timestamp among the release and all required uploads.
	publishedAt time.Time
	// assets holds dated upload identities by filename, including the checksum list.
	assets map[string]githubAsset
	// files maps the original canonical download URLs to the selected asset filenames.
	files map[string]string
}

// verifiedAsset supplies the download location and content integrity for one archive.
type verifiedAsset struct {
	// url is the canonical public download URL.
	url string
	// integrity is the SRI sha256 value of verified publisher bytes.
	integrity string
	// path is the raw, digest-verified cache file for staged consumer verification.
	path string
}

// eligibilityError distinguishes incomplete publication evidence from a current pin.
type eligibilityError struct {
	// reason identifies a specific missing or invalid release asset or date.
	reason string
}

// Error reports the reason the release cannot be selected.
func (e *eligibilityError) Error() string { return e.reason }

// releaseAssetURL constructs a canonical release download URL from its validated components.
func releaseAssetURL(repo, tag, name string) string {
	return "https://github.com/" + repo + "/releases/download/" + url.PathEscape(tag) + "/" + url.PathEscape(name)
}

// selectRelease checks the publication evidence for every asset the source would select.
func selectRelease(source releaseSource, r githubRelease, version string, cutoff time.Time) (*selectedRelease, *eligibilityError) {
	if r.PublishedAt.IsZero() {
		return nil, &eligibilityError{fmt.Sprintf("%s has no publication time", r.TagName)}
	}
	release := &selectedRelease{
		repo: source.repo, tag: r.TagName, version: version, publishedAt: r.PublishedAt,
		assets: make(map[string]githubAsset, len(source.files)+1),
		files:  make(map[string]string, len(source.files)),
	}
	origins := make(map[string]string, len(source.files))
	for original, file := range source.files {
		name := source.assetName(file, version)
		if previous, exists := origins[name]; exists && previous != file {
			return nil, &eligibilityError{fmt.Sprintf("%s maps distinct pinned assets to %q", r.TagName, name)}
		}
		origins[name] = file
		release.files[original] = name
		release.assets[name] = githubAsset{}
	}
	// Prefer a specifically named SHA-256 list. A single generic checksum list
	// can supply older uploads with no GitHub digest; its records must be SHA-256.
	var fallback []string
	missingDigest := false
	for _, asset := range r.Assets {
		if _, selected := release.assets[asset.Name]; selected && asset.Digest == "" {
			missingDigest = true
		}
		name := strings.ToLower(asset.Name)
		switch {
		case name == "sha256sums.txt" || name == "sha256sums" || name == "sha256sum.txt":
			if release.sums != "" {
				return nil, &eligibilityError{fmt.Sprintf("%s has ambiguous SHA-256 checksum lists", r.TagName)}
			}
			release.sums = asset.Name
		case name == "checksums.txt" || strings.HasSuffix(name, "_checksums.txt") || strings.HasSuffix(name, "_sha256sums.txt"):
			fallback = append(fallback, asset.Name)
		}
	}
	if release.sums == "" && missingDigest && len(fallback) == 1 {
		release.sums = fallback[0]
	}
	if release.sums != "" {
		release.assets[release.sums] = githubAsset{}
	}
	for _, asset := range r.Assets {
		previous, needed := release.assets[asset.Name]
		if !needed {
			continue
		}
		if previous.Name != "" || asset.State != "uploaded" || asset.CreatedAt.IsZero() {
			return nil, &eligibilityError{fmt.Sprintf("%s has incomplete or ambiguous upload metadata for %q", r.TagName, asset.Name)}
		}
		if asset.Digest == "" && asset.ID <= 0 {
			return nil, &eligibilityError{fmt.Sprintf("%s has no upload identity or SHA-256 for %q", r.TagName, asset.Name)}
		}
		if asset.Digest != "" {
			value, sha256Prefix := strings.CutPrefix(asset.Digest, "sha256:")
			hash, err := hex.DecodeString(value)
			if err != nil || len(hash) != sha256.Size || !sha256Prefix {
				return nil, &eligibilityError{fmt.Sprintf("%s has invalid SHA-256 for %q", r.TagName, asset.Name)}
			}
		}
		release.assets[asset.Name] = asset
		for _, t := range []time.Time{asset.CreatedAt, asset.UpdatedAt} {
			if t.After(release.publishedAt) {
				release.publishedAt = t
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(release.assets)) {
		asset := release.assets[name]
		if asset.Name == "" {
			return nil, &eligibilityError{fmt.Sprintf("%s is missing required upload %q", r.TagName, name)}
		}
		if release.sums == "" && asset.Digest == "" {
			return nil, &eligibilityError{fmt.Sprintf("%s has neither an asset digest nor publisher checksum file for %q", r.TagName, name)}
		}
	}
	if release.publishedAt.After(cutoff) {
		return nil, &eligibilityError{fmt.Sprintf("%s has a publication or upload time %s after cutoff %s", r.TagName, release.publishedAt.Format(time.RFC3339), cutoff.Format(time.RFC3339))}
	}
	return release, nil
}

// githubJSON is the GitHub API representation used for both release listings and individual tags.
const githubJSON = "application/vnd.github+json"

// exactURL identifies a tag in the same repository as its source listing.
func (p *githubPublisher) exactURL(repo, tag string) string {
	return p.apiBase + "/repos/" + repo + "/releases/tags/" + url.PathEscape(tag)
}

// rememberRelease stores a listed release for exact replay, retaining the source page's fetch time.
func (p *githubPublisher) rememberRelease(ctx context.Context, repo string, release githubRelease, fetched time.Time) error {
	path := p.recordPath(p.exactURL(repo, release.TagName), githubJSON)
	data, err := json.Marshal(release)
	if err != nil {
		return fmt.Errorf("encode metadata for %s %s: %w", repo, release.TagName, err)
	}
	if err := withDirectoryLock(ctx, p.directory, func() error {
		now := p.now()
		if now.Sub(fetched) >= fetchCacheTTL || now.Before(fetched) {
			return nil
		}
		if _, previous := readCacheRecord(path, now, 16<<20); !previous.Before(fetched) {
			return nil
		}
		if err := writeCacheRecord(path, data, fetched); err != nil {
			return fmt.Errorf("store exact release metadata: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("cache %s %s from its release listing: %w", repo, release.TagName, err)
	}
	return nil
}

// latest selects by numeric release version across all release pages, without fetching binaries.
func (p *githubPublisher) latest(ctx context.Context, source releaseSource, cutoff time.Time) (*selectedRelease, error) {
	var best *selectedRelease
	var bestMetadata githubRelease
	var bestFetched time.Time
	var unavailable *eligibilityError
	var newestUnavailable string
	for page := 1; ; page++ {
		address := fmt.Sprintf("%s/repos/%s/releases?per_page=100&page=%d", p.apiBase, source.repo, page)
		var releases []githubRelease
		fetched, err := p.fetch(ctx, address, address, githubJSON, 96<<20, func(data []byte) error {
			releases = nil
			if err := json.Unmarshal(data, &releases); err != nil {
				return fmt.Errorf("decode release listing: %w", err)
			}
			if releases == nil || len(releases) > 100 {
				return fmt.Errorf("invalid GitHub release page")
			}
			for _, release := range releases {
				if release.TagName == "" {
					return fmt.Errorf("GitHub release is missing tag_name")
				}
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("list releases of %s: %w", source.repo, err)
		}
		for _, r := range releases {
			version, ok := source.version(r.TagName)
			if !ok || r.Draft || r.Prerelease || compareVersions(version, source.current) <= 0 || (best != nil && compareVersions(version, best.version) <= 0) {
				continue
			}
			candidate, issue := selectRelease(source, r, version, cutoff)
			if issue != nil {
				if unavailable == nil || compareVersions(version, newestUnavailable) > 0 {
					unavailable, newestUnavailable = issue, version
				}
				continue
			}
			best, bestMetadata, bestFetched = candidate, r, fetched
		}
		if len(releases) < 100 {
			if best == nil && unavailable != nil {
				return nil, unavailable
			}
			if best != nil {
				if err := p.rememberRelease(ctx, source.repo, bestMetadata, bestFetched); err != nil {
					return nil, fmt.Errorf("retain selected release: %w", err)
				}
			}
			return best, nil
		}
	}
}

// exact retrieves metadata by exact tag, independently of the listing cache.
func (p *githubPublisher) exact(ctx context.Context, source releaseSource, version string, cutoff time.Time) (*selectedRelease, error) {
	tag := source.tag(version)
	if v, ok := source.version(tag); !ok || v != version {
		return nil, fmt.Errorf("invalid exact version %q for %s", version, source.repo)
	}
	address := p.exactURL(source.repo, tag)
	var r githubRelease
	_, err := p.fetch(ctx, address, address, githubJSON, 16<<20, func(data []byte) error {
		r = githubRelease{}
		if err := json.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("decode GitHub release: %w", err)
		}
		if r.TagName != tag {
			return fmt.Errorf("expected tag %q, got %q", tag, r.TagName)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("get exact release %s of %s: %w", tag, source.repo, err)
	}
	if r.Draft || r.Prerelease {
		return nil, fmt.Errorf("%s %s is a draft or prerelease", source.repo, tag)
	}
	release, issue := selectRelease(source, r, version, cutoff)
	if issue != nil {
		return nil, fmt.Errorf("check release %s: %w", version, issue)
	}
	return release, nil
}

// parseChecksums reads a GNU sha256sum listing, retaining filenames with spaces.
func parseChecksums(data []byte) (map[string][]byte, error) {
	checksums := make(map[string][]byte)
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		const digits = 2 * sha256.Size
		if len(line) <= digits+1 || (line[digits] != ' ' && line[digits] != '\t') {
			return nil, fmt.Errorf("invalid SHA-256 checksum record")
		}
		hash, err := hex.DecodeString(line[:digits])
		if err != nil {
			return nil, fmt.Errorf("decode publisher checksum: %w", err)
		}
		name := strings.TrimSpace(line[digits:])
		name = strings.TrimPrefix(strings.TrimPrefix(name, "*"), "./")
		if _, exists := checksums[name]; exists {
			return nil, fmt.Errorf("duplicate publisher checksum for %q", name)
		}
		checksums[name] = hash
	}
	return checksums, nil
}

// assetLocation binds a download to the release metadata used to establish publication age.
// A digest authenticates bytes at the public URL; otherwise use the immutable asset ID.
func (p *githubPublisher) assetLocation(release *selectedRelease, name string) (address, cacheKey string) {
	asset := release.assets[name]
	if asset.Digest != "" {
		return releaseAssetURL(release.repo, release.tag, name), release.repo + ":checksum:" + asset.Digest
	}
	address = fmt.Sprintf("%s/repos/%s/releases/assets/%d", p.apiBase, release.repo, asset.ID)
	return address, address
}

// verifyGitHubDigest checks GitHub's published checksum when available.
func verifyGitHubDigest(data []byte, asset githubAsset) error {
	if asset.Digest != "" && !strings.EqualFold(asset.Digest, fmt.Sprintf("sha256:%x", sha256.Sum256(data))) {
		return fmt.Errorf("GitHub metadata SHA-256 mismatch for %q", asset.Name)
	}
	return nil
}

// verify checks each selected binary against publisher checksums, including cache hits.
func (p *githubPublisher) verify(ctx context.Context, release *selectedRelease) (map[string]verifiedAsset, error) {
	checksums := make(map[string][]byte, len(release.files))
	if release.sums != "" {
		checksumURL, checksumKey := p.assetLocation(release, release.sums)
		_, err := p.fetch(ctx, checksumURL, checksumKey, "application/octet-stream", 4<<20, func(data []byte) error {
			if err := verifyGitHubDigest(data, release.assets[release.sums]); err != nil {
				return fmt.Errorf("verify dated checksum file: %w", err)
			}
			values, err := parseChecksums(data)
			if err != nil {
				return fmt.Errorf("read release checksums: %w", err)
			}
			checksums = values
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("obtain release checksums: %w", err)
		}
	}
	verified := make(map[string]verifiedAsset, len(release.files))
	for _, original := range slices.Sorted(maps.Keys(release.files)) {
		name := release.files[original]
		hash := checksums[name]
		if value, ok := strings.CutPrefix(release.assets[name].Digest, "sha256:"); ok {
			githubHash, err := hex.DecodeString(value)
			if err != nil {
				return nil, fmt.Errorf("decode GitHub SHA-256 for %q: %w", name, err)
			}
			if hash != nil && !bytes.Equal(hash, githubHash) {
				return nil, fmt.Errorf("publisher and GitHub checksums disagree for %q", name)
			}
			hash = githubHash
		}
		if len(hash) != sha256.Size {
			return nil, fmt.Errorf("missing publisher SHA-256 for %q", name)
		}
		address, _ := p.assetLocation(release, name)
		path, err := p.fetchAsset(ctx, address, hash)
		if err != nil {
			return nil, fmt.Errorf("verify %s asset %q: %w", release.repo, name, err)
		}
		verified[original] = verifiedAsset{url: releaseAssetURL(release.repo, release.tag, name), integrity: "sha256-" + base64.StdEncoding.EncodeToString(hash), path: path}
	}
	return verified, nil
}
