package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// checkoutGit runs Git at the checked worktree with an explicit argument vector.
func checkoutGit(ctx context.Context, opts options, diagnostics io.Writer, input io.Reader, arguments ...string) ([]byte, error) {
	git := opts.git
	if git == "" {
		git = "git"
	}
	cmd := exec.CommandContext(ctx, git, arguments...)
	cmd.Dir = opts.repository
	cmd.Stdin = input
	cmd.Stderr = diagnostics
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run git %s: %w", arguments[0], err)
	}
	return output, nil
}

// prepareCheckout verifies the checkout and writes the scanner exclusion list.
func prepareCheckout(ctx context.Context, opts options, exclusions string, diagnostics io.Writer) (string, error) {
	runGit := func(arguments ...string) ([]byte, error) {
		output, err := checkoutGit(ctx, opts, diagnostics, nil, arguments...)
		if err != nil {
			return nil, fmt.Errorf("inspect checkout: %w", err)
		}
		return output, nil
	}
	head, err := runGit("rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("identify checkout revision: %w", err)
	}
	commit := strings.TrimSpace(string(head))
	if !commitPattern.MatchString(commit) {
		return "", errors.New("invalid checkout commit ID")
	}
	if _, err := runGit("diff", "--no-ext-diff", "--quiet", commit, "--"); err != nil {
		return "", fmt.Errorf("checkout scan requires tracked files to match %s: %w", commit, err)
	}
	if err := verifyCheckoutLFS(ctx, opts, diagnostics); err != nil {
		return "", err
	}
	untracked, err := runGit("ls-files", "--others", "--directory", "-z")
	if err != nil {
		return "", fmt.Errorf("list untracked paths: %w", err)
	}
	patterns := []string{`^\.git(/|$)`}
	for _, name := range strings.Split(string(untracked), "\x00") {
		if name == "" {
			continue
		}
		path := regexp.QuoteMeta(strings.TrimSuffix(name, "/"))
		path = strings.NewReplacer("\n", `\n`, "\r", `\r`).Replace(path)
		patterns = append(patterns, "^"+path+"(/|$)")
	}
	if err := os.WriteFile(exclusions, []byte(strings.Join(patterns, "\n")+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("write checkout scan exclusions: %w", err)
	}
	return commit, nil
}

// resolveCheckoutApprovals makes file-bound approvals available only for matching checkout content.
func resolveCheckoutApprovals(repository, commit string, approved map[location]string) error {
	root, err := os.OpenRoot(repository)
	if err != nil {
		return fmt.Errorf("open checkout root: %w", err)
	}
	defer root.Close()
	digests := make(map[string]string)
	for key, reason := range approved {
		if key.FileSHA256 == "" {
			continue
		}
		digest, exists := digests[key.Path]
		if !exists {
			digest, err = checkoutFileDigest(root, key.Path)
			if err != nil {
				return fmt.Errorf("read checkout approval file %q: %w", key.Path, err)
			}
			digests[key.Path] = digest
		}
		if digest == key.FileSHA256 {
			resolved := location{Detector: key.Detector, Path: key.Path, Commit: commit, Line: key.Line}
			if _, exists := approved[resolved]; !exists {
				approved[resolved] = reason
			}
		}
	}
	return nil
}

// checkoutFileDigest reads regular files within the checkout and leaves absent or nonregular files unmatched.
func checkoutFileDigest(root *os.Root, path string) (string, error) {
	info, err := root.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("stat file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", nil
	}
	file, err := root.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	digest := sha256.New()
	_, readErr := io.Copy(digest, file)
	if err := errors.Join(readErr, file.Close()); err != nil {
		return "", fmt.Errorf("hash file: %w", err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// verifyCheckoutLFS only requires git-lfs in repositories using its filter.
func verifyCheckoutLFS(ctx context.Context, opts options, diagnostics io.Writer) error {
	paths, err := checkoutGit(ctx, opts, diagnostics, nil, "ls-files", "-z")
	if err != nil {
		return fmt.Errorf("list tracked paths: %w", err)
	}
	attributes, err := checkoutGit(ctx, opts, diagnostics, bytes.NewReader(paths), "check-attr", "--cached", "-z", "--stdin", "filter")
	if err != nil {
		return fmt.Errorf("inspect tracked filters: %w", err)
	}
	if !bytes.Contains(attributes, []byte("\x00filter\x00lfs\x00")) {
		return nil
	}
	lfs, err := checkoutGit(ctx, opts, diagnostics, nil, "lfs", "ls-files", "--json")
	if err != nil {
		return fmt.Errorf("list Git LFS files: %w", err)
	}
	var manifest struct {
		// Files is the Git LFS inventory for the checkout.
		Files []struct {
			// Name is the tracked path relative to the worktree.
			Name string `json:"name"`
			// Checkout reports whether the worktree contains the payload.
			Checkout bool `json:"checkout"`
		} `json:"files"`
	}
	if err := json.Unmarshal(lfs, &manifest); err != nil {
		return fmt.Errorf("decode Git LFS inventory: %w", err)
	}
	for _, file := range manifest.Files {
		if !file.Checkout {
			return fmt.Errorf("Git LFS payload %q is not materialized", file.Name)
		}
	}
	return nil
}
