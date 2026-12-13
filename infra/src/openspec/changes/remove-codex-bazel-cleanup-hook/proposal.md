## Why

Ending a Codex session can discard build outputs still useful to other sessions in the same worktree.

## What Changes

Remove the repository's Bazel cleanup registration and its managed trust entry. Keep manual cleanup available.

## Capabilities

### New Capabilities

- `bazel-cleanup-trigger`: End a Codex session without starting Bazel cleanup.

## Impact

The project configuration and Ansible defaults change. No host deployment or replacement trigger is included.
