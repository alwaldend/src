## Why

Harbor needs its own Kubernetes target before central Flux can deploy
the registry. The API and node names are already declared.

## What Changes

Publish the two DC1 DNS entries and define a separate Terraform setup
root for one Talos VM, Kubernetes bootstrap and Vault access.

## Capabilities

### Modified Capabilities

- `infra-harbor` adds a single-node cluster with restricted API access.

## Impact

Keep registry data and application delivery outside cluster setup. Only
the DNS root is deployed in this change.
