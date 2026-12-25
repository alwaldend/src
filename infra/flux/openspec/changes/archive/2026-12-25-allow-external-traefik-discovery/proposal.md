## Why

Both shared gateways need private Kubernetes API access before they can discover routes.

## What Changes

Allow the two gateway hosts through Talos and bind separate read-only identities.

## Capabilities

### Modified Capabilities

- `infra-flux` gains scoped external ingress discovery.

## Impact

Flux setup and workloads change. Browser routes and gateway credentials stay unchanged.
