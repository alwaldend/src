## Why

The bare-metal Vault host needs a reachable time source and a way to repair synchronization while Vault remains running.

## What Changes

- Package an Ansible entry point that runs only the Vault role's existing time tasks.
- Verify Vault process continuity across the Chrony run.

## Capabilities

### Modified Capabilities

- `infra-vault` gains a scoped time synchronization workflow.

## Impact

Vault's bare-metal Ansible deployment.
