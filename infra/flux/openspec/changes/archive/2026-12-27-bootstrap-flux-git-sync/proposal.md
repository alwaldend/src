## Why

Flux can reach registered clusters, but the management cluster has no Git source.

## What Changes

Configure FluxInstance sync for the platform directory on Forgejo master. Supply the public server CA and an explicit, initially empty Kustomize resource list.

## Capabilities

### Modified Capabilities

- `infra-flux` adds management cluster Git sync.

## Impact

The next workload rollout enables Git reconciliation. Land the path on master first. This change adds no application release.
