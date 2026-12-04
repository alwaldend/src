## Why

Every Vault AppRole needs a private backing export for its Xen Orchestra storage repository.

## What Changes

- Declare a quota-limited encrypted `vm_disks` child within each canonical Vault AppRole namespace and export it over SMB.
- Create missing namespace declarations in the shared NAS root. Keep the existing development namespace in its current state.

## Capabilities

### New Capabilities

- `approle-vm-disk-storage`: protected storage backing the dedicated XO repositories.

## Impact

Adds an independent Terraform root using the existing NAS provider and XCP-ng mount identity. Existing AppRole data namespaces retain their independent lifecycle.
