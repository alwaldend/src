## Why

Dedicated clusters need a way to authorize their own Flux deployer during bootstrap.

## What Changes

Add an explicit `flux_admin` opt-in that creates one inline ClusterRoleBinding on control planes.

## Capabilities

### Modified Capabilities

- `project-tf-modules` covers destination administrator access.

## Impact

A separate username prefix isolates the administrator binding from default authentication. Talos can retain previously applied inline resources until manifest synchronization.
