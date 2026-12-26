# approle-vm-disk-storage Specification

## Purpose

The NAS exports encrypted, quota-limited VM disk datasets for each eligible
AppRole while preserving existing storage ownership.

## Requirements

### Requirement: Export dedicated AppRole VM storage

The NAS SHALL declare a quota-limited encrypted `vm_disks` dataset within each namespace for a member of the canonical Vault AppRole group. It SHALL publish each dataset as `<approle>_vm_disks` from the NAS VM storage Terraform state.

#### Scenario: NAS provisions namespaces for VM disk storage

- **WHEN** an AppRole joins the canonical Vault group and the shared NAS stage is applied
- **THEN** the shared NAS stage SHALL provision its namespace with the corresponding NAS account as owner and XCP-ng traversal
- **AND** the development NAS stage SHALL retain ownership of its existing namespace

#### Scenario: An AppRole joins the canonical group

- **WHEN** a new AppRole is registered and the NAS VM storage configuration is applied
- **THEN** the NAS SHALL declare the disk dataset under the AppRole's namespace and create its SMB export with the existing mandatory SMB encryption policy
- **AND** the export SHALL allow the XCP-ng mount identity from the configured host

#### Scenario: Existing AppRole storage is present

- **WHEN** the VM storage configuration is applied
- **THEN** existing AppRole data namespaces and the runner cache SHALL retain their separate state and export identities
