# alwaldend-ca Specification

## Purpose

Allow NixOS systems to trust the Alwaldend server CA chain using the repository's public certificate snapshot.

## Requirements

### Requirement: Reusable Alwaldend CA trust

The flake SHALL export `nixosModules.alwaldend_ca` to extend the system CA bundle independently of hardware configuration.

#### Scenario: Import the trust module

- **WHEN** a NixOS configuration imports the module
- **THEN** its system trust bundle includes the Alwaldend server CA chain and retains the standard public CAs
- **AND** the flake obtains the certificates from the checked-in snapshot without contacting Vault

#### Scenario: Boot the Zenbook live image

- **WHEN** the live system uses its system CA bundle
- **THEN** it trusts the Alwaldend server CA chain without a manual installation
