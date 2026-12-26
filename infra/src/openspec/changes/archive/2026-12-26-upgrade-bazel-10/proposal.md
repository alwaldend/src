## Why

Bazel 9.3.1 rejects the startup option that removes worktree outputs on server
shutdown. Use Bazel 10 to reclaim idle workspace outputs.

## What Changes

Update the verified Bazelisk pin and reconcile dependency resolution. Enable
cleanup after four idle hours in the project without changing host defaults.

## Capabilities

### Modified Capabilities

- repository: Reproducible Bazel development

## Impact

Root workspace builds, tests and module resolution.
