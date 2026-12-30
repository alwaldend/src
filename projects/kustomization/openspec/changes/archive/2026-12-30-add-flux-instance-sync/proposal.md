## Why

Flux bootstrap shares the operator and server CA across clusters. Deployment-specific sync settings belong to the owning cluster.

## What Changes

Give the reusable components separate Bazel packages and describe package ownership in repo-kustomize.

## Capabilities

### Modified Capabilities

- `project-kustomization` defines the package boundary for reusable bases and infrastructure overlays.

## Impact

The Flux Terraform root and image inventory test consume the new labels. Rendered objects stay the same.
