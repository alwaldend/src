## Why

Direct commands still compile shared helpers across worktrees.

## What Changes

Use the shared command configuration and AL executable in the workspace Vault command map. Keep certificate login scoped to its smaller configuration.

## Capabilities

### New Capabilities

- `workspace-vault-commands` covers reuse by shared developer commands.

## Impact

Workspace Vault wrappers. No change to authentication or CLI selection.
