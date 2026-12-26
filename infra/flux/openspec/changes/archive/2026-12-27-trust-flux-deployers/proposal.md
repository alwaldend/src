## Why

Harbor needs to authenticate a dedicated deployment identity issued by the Flux cluster.

## What Changes

- Publish the public issuer details separately from administrator access. Allow registered nodes to discover signing keys. Enable object identity for helm-controller and create a local account with no workload permissions.

## Capabilities

### New Capabilities

### Modified Capabilities

- `infra-flux` – Publish the public issuer details separately from administrator access. Allow registered nodes to discover signing keys. Enable object identity for helm-controller and create a local account with no workload permissions.

## Impact

Flux Talos setup and the FluxInstance release.
