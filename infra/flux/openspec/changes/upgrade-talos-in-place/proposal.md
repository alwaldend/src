## Why

Flux has one etcd member and one worker. Replacing a VM for a patch release discards its node disks and can destroy the cluster.

## What Changes

Treat the Xen Orchestra template as a creation input. Configure the shared Talos patch workflow with a read-only check, explicit execution and sequential health gates.

## Capabilities

### New Capabilities

- `infra-flux` gains in-place Talos patch upgrades.

## Impact

The workflow reboots one node at a time. The Kubernetes API and worker workloads each have a maintenance interruption.
