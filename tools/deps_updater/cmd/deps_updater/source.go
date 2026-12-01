package main

import (
	"cmp"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// releaseSource identifies the GitHub release and asset naming convention used by a group.
type releaseSource struct {
	// repo is the case-preserving GitHub owner/repository path.
	repo string
	// current is the version selected in the source lock.
	current string
	// tagPrefix precedes the version in the publisher's tag.
	tagPrefix string
	// files maps each distinct pinned download URL to its asset filename.
	files map[string]string
}

// stableVersion accepts stable decimal release numbers, including calendar versions.
var stableVersion = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

// repositoryName bounds each owner or repository component used by the GitHub API.
var repositoryName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// tag constructs the exact upstream tag for a version.
func (s releaseSource) tag(version string) string { return s.tagPrefix + version }

// version extracts a stable release number from a tag using this owner's convention.
func (s releaseSource) version(tag string) (string, bool) {
	v, ok := strings.CutPrefix(tag, s.tagPrefix)
	return v, ok && stableVersion.MatchString(v)
}

// compareVersions compares decimal release components without integer overflow.
// Missing trailing components compare equal to zero.
func compareVersions(a, b string) int {
	for a != "" || b != "" {
		var left, right string
		left, a, _ = strings.Cut(a, ".")
		right, b, _ = strings.Cut(b, ".")
		left, right = strings.TrimLeft(left, "0"), strings.TrimLeft(right, "0")
		if order := cmp.Compare(len(left), len(right)); order != 0 {
			return order
		}
		if order := strings.Compare(left, right); order != 0 {
			return order
		}
	}
	return 0
}

// embeddedNumber matches complete dotted numbers in filenames and archive paths.
var embeddedNumber = regexp.MustCompile(`[0-9]+(\.[0-9]+)*`)

// assetName substitutes the selected release number when it is a complete numeric token.
func (s releaseSource) assetName(name, version string) string {
	return embeddedNumber.ReplaceAllStringFunc(name, func(number string) string {
		if number == s.current {
			return version
		}
		return number
	})
}

// mentionsVersion detects paths or commands whose meaning could change when another action updates a filename.
func (s releaseSource) mentionsVersion(value any) bool {
	switch value := value.(type) {
	case string:
		return s.assetName(value, "") != value
	case []any:
		return slices.ContainsFunc(value, s.mentionsVersion)
	case map[string]any:
		for key, item := range value {
			if s.mentionsVersion(key) || s.mentionsVersion(item) {
				return true
			}
		}
	}
	return false
}

// addDownload checks that each action selects the same GitHub repository and tag.
func (s *releaseSource) addDownload(address string) error {
	u, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("%w: malformed release URL", errMapping)
	}
	if u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%w: expected a direct HTTPS GitHub release download", errMapping)
	}
	parts := strings.Split(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if len(parts) != 6 || parts[2] != "releases" || parts[3] != "download" {
		return fmt.Errorf("%w: expected /OWNER/REPO/releases/download/TAG/ASSET", errMapping)
	}
	repo := parts[0] + "/" + parts[1]
	tag, tagErr := url.PathUnescape(parts[4])
	file, fileErr := url.PathUnescape(parts[5])
	if tagErr != nil || fileErr != nil || tag == "" || file == "" || file == "." || file == ".." ||
		strings.ContainsAny(file, "/\\\r\n\x00") || strings.ContainsAny(tag, "\\\r\n\x00") {
		return fmt.Errorf("%w: invalid GitHub release path component", errMapping)
	}
	for _, part := range []string{parts[0], parts[1]} {
		if part == "." || part == ".." || !repositoryName.MatchString(part) {
			return fmt.Errorf("%w: invalid GitHub owner or repository", errMapping)
		}
	}
	if releaseAssetURL(repo, tag, file) != address {
		return fmt.Errorf("%w: noncanonical GitHub release download", errMapping)
	}
	prefix, ok := strings.CutSuffix(tag, s.current)
	if !ok || (prefix != "" && strings.ContainsAny(prefix[len(prefix)-1:], "0123456789.")) || !stableVersion.MatchString(s.current) {
		return fmt.Errorf("%w: release tag %q does not match declared stable version %q", errMapping, tag, s.current)
	}
	if s.repo != "" && (!strings.EqualFold(s.repo, repo) || s.tagPrefix != prefix) {
		return fmt.Errorf("%w: downloads refer to multiple GitHub repositories or tags", errMapping)
	}
	if s.repo == "" {
		s.repo, s.tagPrefix = repo, prefix
	}
	s.files[address] = file
	return nil
}
