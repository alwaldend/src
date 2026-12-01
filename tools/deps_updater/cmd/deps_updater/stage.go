package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"git.alwaldend.com/alwaldend/src/tools/rules_binary_toolchain/pkg/config"
)

// withDirectoryLock serializes cooperating processes using a stable directory inode.
// Closing the descriptor releases the advisory lock, including after process death.
func withDirectoryLock(ctx context.Context, dir string, action func() error) error {
	f, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("open directory %q for locking: %w", dir, err)
	}
	defer f.Close()
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("wait for directory %q: %w", dir, err)
		}
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			if err := action(); err != nil {
				return fmt.Errorf("operate in %q: %w", dir, err)
			}
			return nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			return fmt.Errorf("lock directory %q: %w", dir, err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for directory %q: %w", dir, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// runInCheckout runs an owner tool in an explicit checkout, keeping diagnostics separate from stdout.
func runInCheckout(ctx context.Context, dir, tool string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GITHUB_TOKEN", "GH_TOKEN":
			return true
		}
		return false
	})
	cmd.Env = append(env, "GIT_LFS_SKIP_SMUDGE=1", "GIT_LITERAL_PATHSPECS=1", "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("run %s %v in %s: %w: %s", tool, args, dir, err, bytes.TrimSpace(exit.Stderr))
		}
		return nil, fmt.Errorf("run %s in %s: %w", tool, dir, err)
	}
	return out, nil
}

// changedPaths reports tracked changes, index changes, and unignored new files below the selected paths.
func changedPaths(ctx context.Context, dir, git string, paths []string) ([]string, error) {
	args := append([]string{"status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--"}, paths...)
	data, err := runInCheckout(ctx, dir, git, args...)
	if err != nil {
		return nil, fmt.Errorf("inspect changes in %q: %w", dir, err)
	}
	var changed []string
	for _, record := range bytes.Split(bytes.TrimSuffix(data, []byte{0}), []byte{0}) {
		if len(record) == 0 {
			continue
		}
		if len(record) < 4 || record[2] != ' ' {
			return nil, fmt.Errorf("invalid Git status entry %q", record)
		}
		changed = append(changed, string(record[3:]))
	}
	return changed, nil
}

// replacement records the checked-in preimage and the verified result of a single owner update.
type replacement struct {
	// Path is a repository-relative tracked lock path.
	Path string `json:"path"`
	// Mode retains the caller's file permissions.
	Mode os.FileMode `json:"mode"`
	// Installed is the SHA-256 digest of the staged output.
	Installed string `json:"installedSha256"`
}

// updateJournal identifies the commit supplying rollback bytes for an interrupted batch.
type updateJournal struct {
	// Head identifies the commit whose inputs were verified before publication.
	Head string `json:"head"`
	// Replacements lists the allowed destinations, including any not yet installed.
	Replacements []replacement `json:"replacements"`
}

// validUpdatePath allows normalized working-tree paths to tracked files.
func validUpdatePath(path string) bool {
	return filepath.IsLocal(path) && filepath.Clean(path) == path && path != "." && path != ".git" && !strings.HasPrefix(path, ".git/")
}

// updateFile reads a regular file below root without following a symlink through any path component.
func updateFile(root, path string) ([]byte, os.FileMode, error) {
	if !validUpdatePath(path) {
		return nil, 0, fmt.Errorf("invalid repository path %q", path)
	}
	full := filepath.Join(root, path)
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return nil, 0, fmt.Errorf("resolve %q: %w", full, err)
	}
	if full != resolved {
		return nil, 0, fmt.Errorf("symlink in repository path %q", path)
	}
	info, err := os.Stat(full)
	if err != nil {
		return nil, 0, fmt.Errorf("inspect %q: %w", full, err)
	}
	if !info.Mode().IsRegular() || info.Size() > 32<<20 {
		return nil, 0, fmt.Errorf("expected a regular file up to 32 MiB at %q", path)
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return nil, 0, fmt.Errorf("read %q: %w", full, err)
	}
	return data, info.Mode().Perm(), nil
}

// syncStageDir makes a journal creation, replacement, or removal durable.
func syncStageDir(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open directory %q: %w", path, err)
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("sync directory %q: %w", path, err)
	}
	return nil
}

// installUpdateFile syncs a complete sibling and rechecks the expected bytes and permissions immediately before rename.
func installUpdateFile(path string, data []byte, mode os.FileMode, expected []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".deps-updater-*")
	if err != nil {
		return fmt.Errorf("prepare replacement for %q: %w", path, err)
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Chmod(mode), f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("write replacement for %q: %w", path, err)
	}
	if expected != nil {
		current, permissions, err := updateFile(dir, filepath.Base(path))
		if err != nil {
			return fmt.Errorf("recheck destination preimage: %w", err)
		}
		if permissions != mode || !bytes.Equal(current, expected) {
			return fmt.Errorf("destination %q changed since verification", path)
		}
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("replace %q: %w", path, err)
	}
	if err := syncStageDir(dir); err != nil {
		return fmt.Errorf("persist replacement for %q: %w", path, err)
	}
	return nil
}

// recoverUpdate restores only files still containing bytes installed by the interrupted operation.
func recoverUpdate(ctx context.Context, root, git, journalPath string) error {
	var journal updateJournal
	if err := readJSONFile(journalPath, 8<<20, &journal); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read recovery journal: %w", err)
	}
	if _, err := hex.DecodeString(journal.Head); err != nil || len(journal.Head) != 40 && len(journal.Head) != 64 || len(journal.Replacements) == 0 {
		return fmt.Errorf("invalid update recovery journal %q", journalPath)
	}
	var failure error
	for _, file := range journal.Replacements {
		if !validUpdatePath(file.Path) || file.Mode != file.Mode.Perm() || len(file.Installed) != 2*sha256.Size {
			return fmt.Errorf("invalid recovery destination %q", file.Path)
		}
		if err := restoreStaged(ctx, root, git, journal.Head, file); err != nil {
			failure = errors.Join(failure, err)
		}
	}
	if failure != nil {
		return fmt.Errorf("manual recovery required using %q: %w", journalPath, failure)
	}
	if err := removeUpdateJournal(journalPath); err != nil {
		return fmt.Errorf("finish update recovery: %w", err)
	}
	return nil
}

// restoreStaged restores a verified preimage while holding the same directory lock as the editor.
func restoreStaged(ctx context.Context, root, git, head string, file replacement) error {
	old, err := runInCheckout(ctx, root, git, "cat-file", "blob", head+":"+file.Path)
	if err != nil {
		return fmt.Errorf("read recovery preimage for %q: %w", file.Path, err)
	}
	path := filepath.Join(root, file.Path)
	if err := withDirectoryLock(ctx, filepath.Dir(path), func() error {
		current, mode, err := updateFile(root, file.Path)
		if err != nil {
			return fmt.Errorf("inspect recovery destination: %w", err)
		}
		if mode == file.Mode && bytes.Equal(current, old) {
			return nil
		}
		if mode != file.Mode || fmt.Sprintf("%x", sha256.Sum256(current)) != file.Installed {
			return fmt.Errorf("%q changed since publication", file.Path)
		}
		if err := installUpdateFile(path, old, mode, current); err != nil {
			return fmt.Errorf("restore %q: %w", file.Path, err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("roll back %q: %w", file.Path, err)
	}
	return nil
}

// removeUpdateJournal commits the batch or records the completion of rollback.
func removeUpdateJournal(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove journal %q: %w", path, err)
	}
	if err := syncStageDir(filepath.Dir(path)); err != nil {
		return fmt.Errorf("persist journal removal: %w", err)
	}
	return nil
}

// withTransaction serializes reports and updates over the same worktree state.
func withTransaction(ctx context.Context, root string, operation func(root, state string) error) error {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolve checkout: %w", err)
	}
	const statePath = "out/deps_updater/transaction"
	state := filepath.Join(root, statePath)
	workspace, err := os.OpenRoot(root)
	if err != nil {
		return fmt.Errorf("open transaction checkout: %w", err)
	}
	defer workspace.Close()
	if err := workspace.MkdirAll(statePath, 0o700); err != nil {
		return fmt.Errorf("create update transaction directory: %w", err)
	}
	if actual, err := filepath.EvalSymlinks(state); err != nil || actual != state {
		return fmt.Errorf("transaction directory must resolve to %q", state)
	}
	if err := withDirectoryLock(ctx, state, func() error { return operation(root, state) }); err != nil {
		return fmt.Errorf("dependency transaction: %w", err)
	}
	return nil
}

// applyStage owns the disposable checkout and rolls back interrupted publication under the transaction lock.
func applyStage(ctx context.Context, root, state, git string, inputs, outputs []string, edit func(string) error) (result error) {
	work := filepath.Join(state, "work")
	if err := os.Mkdir(work, 0o700); err != nil {
		return fmt.Errorf("create staging workspace: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(work); err != nil {
			result = errors.Join(result, fmt.Errorf("remove staging checkout: %w", err))
		}
	}()
	journalPath := filepath.Join(state, "recovery.json")
	if err := stageAndInstall(ctx, root, git, filepath.Join(work, "checkout"), journalPath, inputs, outputs, edit); err != nil {
		recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		return errors.Join(err, recoverUpdate(recovery, root, git, journalPath))
	}
	return nil
}

// stageAndInstall verifies a disposable checkout, writes a durable journal, and commits the batch.
func stageAndInstall(ctx context.Context, root, git, stage, journalPath string, inputs, outputs []string, edit func(string) error) error {
	paths := append(slices.Clone(inputs), outputs...)
	if dirty, err := changedPaths(ctx, root, git, paths); err != nil {
		return fmt.Errorf("inspect owner inputs: %w", err)
	} else if len(dirty) != 0 {
		return fmt.Errorf("commit or restore local changes to owner inputs: %q", dirty)
	}
	head, err := runInCheckout(ctx, root, git, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return fmt.Errorf("identify staging commit: %w", err)
	}
	journal := updateJournal{Head: string(bytes.TrimSpace(head))}
	modes := make(map[string]os.FileMode, len(outputs))
	for _, path := range outputs {
		_, mode, err := updateFile(root, path)
		if err != nil {
			return fmt.Errorf("snapshot owner file: %w", err)
		}
		modes[path] = mode
	}
	if _, err := runInCheckout(ctx, root, git, "clone", "--local", "--shared", "--no-checkout", "--", root, stage); err != nil {
		return fmt.Errorf("clone checkout for verification: %w", err)
	}
	if _, err := runInCheckout(ctx, stage, git, "checkout", "--quiet", "--detach", journal.Head); err != nil {
		return fmt.Errorf("check out %s for verification: %w", journal.Head, err)
	}
	if err := edit(stage); err != nil {
		return fmt.Errorf("verify staged update: %w", err)
	}
	changed, err := changedPaths(ctx, stage, git, nil)
	if err != nil {
		return fmt.Errorf("enumerate staged outputs: %w", err)
	}
	if len(changed) != len(outputs) {
		return fmt.Errorf("staged output paths %q differ from planned paths %q", changed, outputs)
	}
	for _, path := range changed {
		if _, planned := modes[path]; !planned {
			return fmt.Errorf("unexpected staged output %q", path)
		}
		data, _, err := updateFile(stage, path)
		if err != nil {
			return fmt.Errorf("inspect staged output: %w", err)
		}
		journal.Replacements = append(journal.Replacements, replacement{Path: path, Mode: modes[path], Installed: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	if dirty, err := changedPaths(ctx, root, git, paths); err != nil {
		return fmt.Errorf("recheck owner inputs: %w", err)
	} else if len(dirty) != 0 {
		return fmt.Errorf("owner inputs changed during verification: %q", dirty)
	}
	currentHead, err := runInCheckout(ctx, root, git, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return fmt.Errorf("recheck staging commit: %w", err)
	}
	if !bytes.Equal(head, currentHead) {
		return fmt.Errorf("checkout HEAD changed during verification")
	}
	data, err := json.Marshal(journal)
	if err != nil {
		return fmt.Errorf("encode recovery journal: %w", err)
	}
	if err := installUpdateFile(journalPath, data, 0o600, nil); err != nil {
		return fmt.Errorf("prepare rollback: %w", err)
	}
	for _, file := range journal.Replacements {
		if err := installStaged(ctx, root, stage, git, journal.Head, file); err != nil {
			return fmt.Errorf("publish verified changes: %w", err)
		}
	}
	if err := removeUpdateJournal(journalPath); err != nil {
		return fmt.Errorf("complete verified update: %w", err)
	}
	return nil
}

// installStaged shares the lock directory's advisory locking protocol with the binary toolchain CLI.
func installStaged(ctx context.Context, root, stage, git, head string, file replacement) error {
	old, err := runInCheckout(ctx, root, git, "cat-file", "blob", head+":"+file.Path)
	if err != nil {
		return fmt.Errorf("read original %q: %w", file.Path, err)
	}
	next, _, err := updateFile(stage, file.Path)
	if err != nil {
		return fmt.Errorf("read staged %q: %w", file.Path, err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(next)) != file.Installed {
		return fmt.Errorf("staged %q changed since verification", file.Path)
	}
	path := filepath.Join(root, file.Path)
	if err := withDirectoryLock(ctx, filepath.Dir(path), func() error {
		if err := installUpdateFile(path, next, file.Mode, old); err != nil {
			return fmt.Errorf("install %q: %w", path, err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("replace %q: %w", path, err)
	}
	return nil
}

// hostBinaries returns the executables exposed by active archives compatible with the current OS and CPU.
func hostBinaries(doc *config.Document, id, version string) []string {
	osName := runtime.GOOS
	if osName == "darwin" {
		osName = "osx"
	}
	cpu := runtime.GOARCH
	switch cpu {
	case "amd64":
		cpu = "x86_64"
	case "arm64":
		cpu = "aarch64"
	case "386":
		cpu = "x86_32"
	}
	names := make(map[string]bool)
	for _, archive := range doc.Archives {
		if archive.ToolchainName != id || archive.ToolchainVersion != version {
			continue
		}
		if archive.Toolchain != nil && slices.ContainsFunc(archive.Toolchain.ExecCompatibleWith, func(label string) bool {
			return label != "@platforms//os:"+osName && label != "@platforms//cpu:"+cpu
		}) {
			continue
		}
		for _, binary := range archive.Binaries {
			names[binary.Name] = true
		}
	}
	return slices.Sorted(maps.Keys(names))
}

// verifyBinaryConsumers builds the batch in one invocation and runs the known shfmt version command.
func verifyBinaryConsumers(ctx context.Context, stage string, checks []consumerCheck) error {
	work := filepath.Dir(stage)
	common := []string{"--lockfile_mode=error", "--symlink_prefix=/"}
	var targets []string
	var versions []consumerCheck
	for _, check := range checks {
		if len(check.binaries) == 0 {
			continue
		}
		dist, err := os.MkdirTemp(work, "distfiles-")
		if err != nil {
			return fmt.Errorf("create distfiles for %s: %w", check.id, err)
		}
		// The enclosing transaction owns all distdirs through the final consumer check.
		for _, asset := range check.assets {
			name, err := url.PathUnescape(filepath.Base(asset.url))
			if err != nil || !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
				return fmt.Errorf("invalid release asset name in %q", asset.url)
			}
			if err := copyVerifiedAsset(asset, filepath.Join(dist, name)); err != nil {
				return fmt.Errorf("stage verified asset %q: %w", name, err)
			}
		}
		common = append(common, "--distdir="+dist)
		for _, name := range check.binaries {
			targets = append(targets, "@"+check.repository+"//:"+name+"_binary")
		}
		if check.id == "shfmt" && slices.Contains(check.binaries, "shfmt") && verifiedShfmtSource(check.assets) {
			versions = append(versions, check)
		}
	}
	if len(targets) == 0 {
		return nil
	}
	run := func(command string, args ...string) ([]byte, error) {
		bazelArgs := append([]string{"--batch", "--output_base=" + filepath.Join(work, "bazel-output"), command}, common...)
		output, err := runInCheckout(ctx, stage, "bazel", append(bazelArgs, args...)...)
		if err != nil {
			return nil, fmt.Errorf("%s staged binary consumers: %w", command, err)
		}
		return output, nil
	}
	// A single run already builds its target before executing it.
	if len(targets) != 1 || len(versions) != 1 {
		if _, err := run("build", targets...); err != nil {
			return fmt.Errorf("verify binary targets: %w", err)
		}
	}
	for _, check := range versions {
		out, err := run("run", "@"+check.repository+"//:shfmt_binary", "--", "--version")
		if err != nil {
			return fmt.Errorf("verify shfmt version: %w", err)
		}
		if strings.TrimPrefix(strings.TrimSpace(string(out)), "v") != strings.TrimPrefix(check.version, "v") {
			return fmt.Errorf("staged shfmt reported %q, expected %s", strings.TrimSpace(string(out)), check.version)
		}
	}
	return nil
}

// verifiedShfmtSource identifies the publisher owning the shfmt version-command contract.
func verifiedShfmtSource(assets map[string]verifiedAsset) bool {
	for _, asset := range assets {
		if !strings.HasPrefix(asset.url, "https://github.com/mvdan/sh/releases/download/") {
			return false
		}
	}
	return len(assets) != 0
}

// copyVerifiedAsset copies the immutable cache object and checks the bytes Bazel will consume.
func copyVerifiedAsset(asset verifiedAsset, destination string) error {
	f, err := os.Open(asset.path)
	if err != nil {
		return fmt.Errorf("open verified cache object: %w", err)
	}
	defer f.Close()
	out, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("create staged asset: %w", err)
	}
	digest := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, digest), f)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return fmt.Errorf("write staged asset: %w", err)
	}
	if asset.integrity != "sha256-"+base64.StdEncoding.EncodeToString(digest.Sum(nil)) {
		return fmt.Errorf("cached release asset for %q has changed", asset.url)
	}
	return nil
}
