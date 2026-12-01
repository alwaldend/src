package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// replaceLock installs verified bytes if the destination still has the requested digest.
func replaceLock(ctx context.Context, path string, expectedDigest string, data []byte) (result error) {
	parent := filepath.Dir(path)
	directory, err := os.Open(parent)
	if err != nil {
		return fmt.Errorf("open lock directory %q: %w", parent, err)
	}
	defer func() {
		if err := directory.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close lock directory %q: %w", parent, err))
		}
	}()
	// The directory inode survives replacement of the lock itself. Closing the
	// descriptor releases this advisory lock, including after process termination.
	if err := acquireDirectoryLock(ctx, directory); err != nil {
		return fmt.Errorf("serialize updates in %q: %w", parent, err)
	}

	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("inspect existing lock %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("existing lock %q must be a regular file", path)
	}
	if next := sha256.Sum256(data); hex.EncodeToString(next[:]) == expectedDigest {
		if err := verifyLockPreimage(ctx, path, expectedDigest, info); err != nil {
			return fmt.Errorf("verify unchanged lock: %w", err)
		}
		return nil
	}

	staged, err := os.CreateTemp(parent, ".binary-toolchain-lock-*")
	if err != nil {
		return fmt.Errorf("create temporary lock for %q: %w", path, err)
	}
	defer func() {
		if result != nil {
			if err := os.Remove(staged.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
				result = errors.Join(result, fmt.Errorf("remove temporary lock %q: %w", staged.Name(), err))
			}
		}
	}()
	_, writeErr := staged.Write(data)
	if err := errors.Join(writeErr, staged.Chmod(info.Mode()), staged.Sync(), staged.Close()); err != nil {
		return fmt.Errorf("stage replacement lock %q: %w", path, err)
	}
	if err := verifyLockPreimage(ctx, path, expectedDigest, info); err != nil {
		return fmt.Errorf("verify destination before replacing lock: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("cancel lock replacement %q: %w", path, err)
	}
	// Writers outside this advisory-lock protocol can still edit the path between
	// the final check and rename. Unix rename has no compare-and-swap predicate.
	if err := os.Rename(staged.Name(), path); err != nil {
		return fmt.Errorf("replace lock %q: %w", path, err)
	}
	if err := directory.Sync(); err != nil {
		return fmt.Errorf("replacement installed in %q but directory sync failed: %w", path, err)
	}
	return nil
}

// acquireDirectoryLock waits for a cooperating writer to finish or for cancellation.
func acquireDirectoryLock(ctx context.Context, directory *os.File) error {
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("wait for directory lock: %w", err)
		}
		err := syscall.Flock(int(directory.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return nil
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return fmt.Errorf("lock directory: %w", err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for directory lock: %w", ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}
}

// verifyLockPreimage checks identity, mode and content after staging, immediately before replacement.
func verifyLockPreimage(ctx context.Context, path, expectedDigest string, original os.FileInfo) (result error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open existing lock %q: %w", path, err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("close existing lock %q: %w", path, err))
		}
	}()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("inspect existing lock %q: %w", path, err)
	}
	if !sameLockState(original, info) {
		return fmt.Errorf("lock %q changed during replacement", path)
	}
	digest := sha256.New()
	var buffer [32 * 1024]byte
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("cancel verification of lock %q: %w", path, err)
		}
		n, readErr := file.Read(buffer[:])
		_, _ = digest.Write(buffer[:n]) // hash.Hash.Write never returns an error.
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return fmt.Errorf("hash existing lock %q: %w", path, readErr)
		}
	}
	if hex.EncodeToString(digest.Sum(nil)) != expectedDigest {
		return fmt.Errorf("stale input digest for lock %q", path)
	}
	current, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("inspect destination after hashing %q: %w", path, err)
	}
	if !sameLockState(info, current) {
		return fmt.Errorf("lock %q changed during verification", path)
	}
	return nil
}

// sameLockState compares a lock's identity and observable metadata across two reads.
func sameLockState(before, after os.FileInfo) bool {
	return os.SameFile(before, after) && before.Mode() == after.Mode() &&
		before.Size() == after.Size() && before.ModTime().Equal(after.ModTime())
}

// createConfig publishes a complete empty config without replacing any existing path.
func createConfig(ctx context.Context, path string, data []byte) (result error) {
	staged, err := os.CreateTemp(filepath.Dir(path), ".binary-toolchain-lock-*")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	defer func() {
		if err := os.Remove(staged.Name()); err != nil {
			result = errors.Join(result, fmt.Errorf("remove temporary config: %w", err))
		}
	}()
	_, writeErr := staged.Write(data)
	if err := errors.Join(writeErr, staged.Sync(), staged.Close()); err != nil {
		return fmt.Errorf("write empty config: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("cancel config creation: %w", err)
	}
	if err := os.Link(staged.Name(), path); err != nil {
		return fmt.Errorf("install new config at %q: %w", path, err)
	}
	return nil
}
