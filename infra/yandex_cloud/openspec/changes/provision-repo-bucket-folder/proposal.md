## Why

The repository bucket needs its own folder credentials.

## What Changes

- Include the bucket's standalone Vault entity in organization folder provisioning.

## Capabilities

### Modified Capabilities

- `infra-yandex-cloud` adds the repository bucket identity to the folder set.

## Impact

The bucket AppRole must exist before the organization plan.
