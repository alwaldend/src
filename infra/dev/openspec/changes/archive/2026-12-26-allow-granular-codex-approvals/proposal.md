## Why

T3 Code cannot start a turn on dev1 when the selected access mode requests granular Codex approvals.

## What Changes

Allow granular approvals alongside the existing policies and provide a dedicated Ansible tag for requirements updates.

## Capabilities

### New Capabilities

- `codex-permissions`: Allow T3 Code to select granular approvals on dev1.

## Impact

The managed requirements apply to all Codex clients on dev1. The default approval policy and permission profiles stay unchanged.
