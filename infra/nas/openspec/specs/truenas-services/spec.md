# truenas-services Specification

## Purpose

Manage the existing NAS storage and Nextcloud lifecycle through simple Terraform
source, with state and credentials independent of DNS management.

## Requirements

### Requirement: Independent service operations

The NAS owner SHALL expose packaged plan, import, and interactive apply commands
with independent state, Vault-injected credentials, and verified TLS.

#### Scenario: Select service configuration

- **WHEN** an operator selects a TrueNAS command
- **THEN** it uses the NAS service backend and connection entry
- **AND** it does not select DNS credentials

### Requirement: Direct declarations for adopted resources

The NAS SHALL retain existing storage and app addresses in Terraform and
manage the physical interface, routing, resolver, UI binding and Nextcloud
network settings. App secrets SHALL remain on the appliance.

#### Scenario: Simplify the adopted configuration

- **WHEN** the interface is adopted
- **THEN** the nine original imported Terraform addresses keep deletion protection and require no moves

#### Scenario: Separate management and application TLS

- **WHEN** the NAS root configures the LAN
- **THEN** management keeps its reserved address, gateway and resolver
- **AND** Nextcloud publishes HTTPS only on its dedicated address on TCP 443
- **AND** the app retains its existing certificate and non-network settings

### Requirement: Separate source validation from live operations

Offline checks SHALL validate formatting and the pinned provider schema without
NAS or Vault access. Live validation SHALL use the owning normal-text plan.

#### Scenario: Validate source offline

- **WHEN** formatting and schema checks run
- **THEN** no live credentials or appliance connection are required
