## Why

Clusters need a local controller to sync secrets without a static Vault credential.

## What Changes

Install the pinned External Secrets release from a reusable Kustomization.

## Capabilities

### Modified Capabilities

- `project-kustomization` gains External Secrets support.

## Impact

The consuming cluster selects the workload namespace and its Vault resources.
