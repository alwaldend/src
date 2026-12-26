## Why

The MikroTik provisioner needs to resolve a Vault group and its members.
Consumers should select these permissions without repeating policy names.

## What Changes

Expose two independent, default-off lookup options on the AppRole module.

## Capabilities

### New Capabilities

- `approle-lookup` controls group and entity lookup on AppRole tokens.

## Impact

MikroTik opts into both options. Existing policies and memberships stay intact.
