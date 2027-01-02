## Why

Harbor trusts a deployment identity that the Flux cluster does not create. Each target needs its own identity without duplicating the target list.

## What Changes

- Generate one namespace and deployer per target through platform Git sync.
- Use the same names to select the API clients during Talos setup.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `infra-flux` manages deployment identities from one platform-owned list.

## Impact

Merging enables the Harbor identity on the Flux cluster. Harbor already grants that subject administrator access. No remote workload is registered.
