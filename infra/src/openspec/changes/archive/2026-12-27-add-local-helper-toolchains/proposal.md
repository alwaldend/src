## Why

Running the certificate login command from a fresh worktree can require
compilers for local helpers before authentication. Developers should be able
to reuse explicitly installed helpers across worktrees.

## What Changes

- Generate Bazel toolchains for standalone first-party executables.
- Prefer installed binaries on compatible developer machines, with a source
  fallback, explicit refresh and source-only builds for CI and releases.
- Exercise the complete certificate login wrapper without installing runfiles.

## Capabilities

### New Capabilities

- `local-helper-toolchains` covers discovery, installation and selection.

## Impact

Root Bazel integration, AL configuration and the Vault login target. Authentication
behavior stays with the existing command. No deployment or new external software.
