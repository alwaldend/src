## Why

The upstream Flux Operator Deployment references GHCR. The Flux cluster should pull the published operator from Forgejo.

## What Changes

Add a local overlay that selects the Forgejo image by digest. Expose a self-contained render tree for offline checks.

## Capabilities

### Modified Capabilities

- `project-kustomization` gains the Flux Operator overlay.

## Impact

Render the operator and its prerequisites independently of the FluxInstance and cluster sync.
