## Why

Retire Harbor's deployment source while retaining its DNS records and Vault
AppRoles under Harbor ownership.

## What Changes

- **BREAKING** Remove the Harbor VM setup, Ansible inventory and playbook, cluster
  manifests, and registry configuration commands.
- Transfer the existing Harbor Vault configuration to a standalone AppRole root.
- Keep the existing DNS records and DNS backend.

## Capabilities

### Modified Capabilities

- `infra-harbor` now owns Vault AppRole and DNS packages.

## Impact

Shared Vault resolves the retained identities by name. Fleet security drops
the deleted inventory. The [state transfer record](design.md#state-transfer)
documents the move to the Harbor backend.
