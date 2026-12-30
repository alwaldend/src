## Why

Flux should enforce the repository rule that all Kustomize inputs are vendored. A remote base would let a build fetch content outside the reviewed source artifact.

## What Changes

Configure kustomize-controller to require local resources for every reconciliation.

## Capabilities

### Modified Capabilities

- `infra-flux` enforces local Kustomize inputs in the managed FluxInstance.

## Impact

The FluxInstance chart, its offline tests and the Git sync documentation change. The Forgejo source and remote cluster identities stay in place.
