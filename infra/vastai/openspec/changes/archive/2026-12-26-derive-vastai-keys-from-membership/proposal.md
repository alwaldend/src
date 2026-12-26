## Why

Every rental consumer currently needs separate key, KV, name and policy declarations.

## What Changes

Move the Vast.ai AppRole to its project and derive team keys and delivery
permissions from direct members of a dedicated Vault group.

## Capabilities

### New Capabilities

- `team-keys` manages component keys from Vault membership.

## Impact

The Vast.ai AppRole root manages the group. The team root reads its direct
members. The [deployment receipt](verification.md) records the completed state handoff.
