## Why

GrapheneBook needs a way to fetch Android source trees without duplicating
Repo's manifest handling in Starlark.

## What Changes

Generate a lock from native Repo XML and sync a locked manifest and export a clean tree through a Bazel
repository rule.

## Capabilities

### New Capabilities

- `manifest-checkout` assembles an external repository from a Repo manifest.

## Impact

Only a requested checkout fetches the manifest and its projects.
Android compilation remains separate.
