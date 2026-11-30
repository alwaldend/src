## ADDED Requirements

### Requirement: Harbor AppRole and DNS ownership

Harbor SHALL own its existing Vault AppRoles and DNS Terraform roots. The
DNS root SHALL continue to authenticate as `src_infra_harbor` and use its
existing backend and record declarations.

#### Scenario: Inspect retained infrastructure

- **WHEN** a maintainer inspects the Harbor source packages
- **THEN** the AppRole and DNS roots are available independently
- **AND** Harbor deployment and registry configuration packages are absent

## REMOVED Requirements

### Requirement: Dedicated K3s registry host

**Reason**: Harbor deployment source is retired.

**Migration**: Use the prior revision for historical VM and Ansible definitions.

### Requirement: Remote Flux chart reconciliation

**Reason**: Harbor cluster manifests are retired.

**Migration**: Use the prior revision for historical manifests.

### Requirement: Vault-backed registry identity configuration

**Reason**: Harbor service Terraform is retired.

**Migration**: Existing Vault identity configuration belongs to the standalone AppRole root.

### Requirement: Registry projects and guest access

**Reason**: Harbor service Terraform is retired.

**Migration**: Use the prior revision for historical registry project definitions.
