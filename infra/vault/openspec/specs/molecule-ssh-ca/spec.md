# molecule-ssh-ca Specification

## Purpose

A dedicated Vault SSH issuer signs short-lived Ed25519 user certificates for
the `fedora` account in Molecule tests.

## Requirements

### Requirement: Dedicated Molecule SSH issuer

Vault Terraform SHALL declare a dedicated Ed25519 SSH CA and a signing role
limited to Ed25519 user certificates for the `fedora` principal with a
default lifetime of 15 minutes and a maximum lifetime of one hour.

#### Scenario: Inspect the declared signing role

- **WHEN** an operator reviews the Molecule SSH signing configuration
- **THEN** it uses its own Terraform state, SSH mount, and CA
- **AND** the signing policy permits updates only at `ssh/molecule/sign/smoke`

#### Scenario: Inspect AppRole ownership and bootstrap access

- **WHEN** an operator reviews the Molecule test AppRole configuration
- **THEN** the issuer and AppRole are managed by the same Terraform root and state
- **AND** the bootstrap policy is granted through membership in `global_admins`
