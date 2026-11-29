## Why

Release roles need to sign through Transit without reading the previous
private-key entry.

## What Changes

- Add optional per-key signing permissions to the Vault AppRole module.

## Capabilities

### New Capabilities

- `approle-transit-signing`: Scoped Vault permissions for release signing.

### Modified Capabilities

None.

## Impact

The shared Vault AppRole module and its release-signing consumers.
