## Why

The existing cert-manager mirror stages a chart. Flux needs the installation manifest for the same version.

## What Changes

Package the upstream YAML and license through Bazel and expose a local Kustomize base.

## Impact

No repository capability IDs change. Preserve chart mirroring and verify the tracked files against pinned upstream downloads.
