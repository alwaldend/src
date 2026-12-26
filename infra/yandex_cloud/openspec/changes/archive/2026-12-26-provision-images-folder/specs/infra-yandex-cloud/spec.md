## Purpose

Provision cloud access for infrastructure image publication.

## ADDED Requirements

### Requirement: Provision a standalone Images folder

The organization SHALL include the standalone Images Vault entity in the
shared folder module without requiring general AppRole group membership.

#### Scenario: Resolve the publishing identity

- **WHEN** Terraform resolves the `src_infra_images` Vault entity
- **THEN** the organization provisions one `src-infra-images` folder
- **AND** the account credentials use its corresponding Vault folder path
