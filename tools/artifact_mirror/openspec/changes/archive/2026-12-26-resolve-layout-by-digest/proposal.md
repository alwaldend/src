## Why

Bazel produces untagged OCI layouts. Requiring a local tag forces image owners to copy the layout before publishing it.

## What Changes

Resolve caller-supplied layouts by their inventory digest.

## Capabilities

### New Capabilities

- `oci-publication` accepts pinned manifests regardless of local tags.

## Impact

The Blender and Talos publishers can pass their build outputs directly.
