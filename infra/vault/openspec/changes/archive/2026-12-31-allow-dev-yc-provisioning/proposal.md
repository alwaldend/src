## Why

The dev provisioning root needs the existing Yandex folder account while
the development AppRole has general folder access disabled.

## What Changes

- Allow the development AppRole to read only its folder's IAM key in Yandex's KV subtree.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `development-identity` gains the scoped Yandex provisioning read.

## Impact

Only the standalone dev AppRole configuration changes. Applying it requires separate authorization.
