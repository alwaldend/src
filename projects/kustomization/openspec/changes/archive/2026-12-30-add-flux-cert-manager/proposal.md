## Why

The legacy cert-manager example depends on Helm and lacks the repository's image pins.

## What Changes

Add a reusable local base that directs all runtime image pulls to Forgejo.

## Capabilities

### Modified Capabilities

- `project-kustomization` gains an offline cert-manager installation.

## Impact

The Flux overlay consumes the shared base. Legacy examples remain separate.
