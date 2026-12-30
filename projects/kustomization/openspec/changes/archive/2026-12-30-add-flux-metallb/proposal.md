## Why

The Flux cluster needs MetalLB from local manifests with the mirrored controller and speaker.

## What Changes

Add a reusable native MetalLB base with pinned Forgejo images.

## Capabilities

### Modified Capabilities

- `project-kustomization` supplies the shared MetalLB resources for cluster overlays.

## Impact

Test the rendered images against the existing inventory. Leave address allocation to the cluster.
