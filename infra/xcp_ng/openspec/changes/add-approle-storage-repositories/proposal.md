## Why

AppRoles importing standalone VM disks need administration of their own storage repositories on the shared XCP-ng pool.

## What Changes

- Provision a dedicated SMB storage repository for every member of the canonical Vault AppRole group.
- Delegate XO Admin on each repository to the exact AppRole identity and include it in the corresponding XO resource set.
- Set the website's template and network for a BIOS-booted unikernel.

## Capabilities

### New Capabilities

- `approle-storage-repositories`: dedicated VM storage and scoped disk import.

## Impact

Requires the NAS exports, the existing XCP-ng SMB credential, and synchronized XO identities. Existing provisioning assignments and the runner cache retain their storage IDs.
