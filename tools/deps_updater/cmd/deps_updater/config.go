package main

import (
	"fmt"
	"io/fs"
	"math"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// configPath locates the repository's manager scopes and release policy.
const configPath = "tools/deps_updater/config.json"

// binaryManager identifies the binary toolchain adapter in configuration and plans.
const binaryManager = "binary_toolchain"

// updaterConfig selects manager roots and sets release-age requirements.
type updaterConfig struct {
	// Managers maps each enabled manager to repository-relative directory roots.
	Managers map[string][]string `json:"managers"`
	// MinimumReleaseAgeHours establishes the floor in whole hours. Zero is an explicit value.
	MinimumReleaseAgeHours *int64 `json:"minimumReleaseAgeHours"`
	// WorkspaceOverrides maps repository-relative workspace directories to minimum ages in hours.
	WorkspaceOverrides map[string]*int64 `json:"workspaceOverrides"`
}

// readConfig decodes and validates one configuration snapshot for this checkout.
func readConfig(root string) (*updaterConfig, error) {
	var config updaterConfig
	if err := readJSONFile(filepath.Join(root, configPath), 1<<20, &config); err != nil {
		return nil, fmt.Errorf("read %s: %w", configPath, err)
	}
	if config.Managers == nil || !validAgeHours(config.MinimumReleaseAgeHours) {
		return nil, fmt.Errorf("%s requires managers and a nonnegative minimumReleaseAgeHours", configPath)
	}
	known := map[string]bool{binaryManager: true}
	for _, manager := range otherLockFamilies {
		known[manager] = true
	}
	for manager, roots := range config.Managers {
		if !known[manager] {
			return nil, fmt.Errorf("unknown manager %q in %s", manager, configPath)
		}
		if roots == nil {
			return nil, fmt.Errorf("manager %q in %s needs a directory array", manager, configPath)
		}
		for _, dir := range roots {
			if !configDirectory(dir) {
				return nil, fmt.Errorf("invalid directory %q for manager %q in %s", dir, manager, configPath)
			}
		}
	}
	for dir, override := range config.WorkspaceOverrides {
		if !configDirectory(dir) || !validAgeHours(override) {
			return nil, fmt.Errorf("invalid workspace override %q in %s", dir, configPath)
		}
	}
	return &config, nil
}

// configDirectory accepts canonical slash-separated directories, including the repository root.
func configDirectory(dir string) bool {
	return fs.ValidPath(dir) && !strings.ContainsAny(dir, "\\\x00")
}

// includes tests a discovered owner against its manager's directory boundaries.
func (c *updaterConfig) includes(manager, file string) bool {
	for _, root := range c.Managers[manager] {
		if root == "." || strings.HasPrefix(file, root+"/") {
			return true
		}
	}
	return false
}

// cutoff returns the inclusive latest eligible publication time for an owner.
func (c *updaterConfig) cutoff(owner string, now time.Time) time.Time {
	hours := *c.MinimumReleaseAgeHours
	if override := c.WorkspaceOverrides[path.Dir(owner)]; override != nil {
		hours = max(hours, *override)
	}
	return now.UTC().Add(-time.Duration(hours) * time.Hour)
}

// validAgeHours checks that an explicit nonnegative hour count fits in a duration.
func validAgeHours(hours *int64) bool {
	return hours != nil && *hours >= 0 && *hours <= math.MaxInt64/int64(time.Hour)
}
