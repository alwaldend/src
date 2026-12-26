# images-forgejo-access Specification

## Purpose

Vault group membership lets the Images service sign in to Forgejo and publish
packages without granting source write access.

## Requirements

### Requirement: Images publication access

Vault SHALL expose the Images service entity to the existing Forgejo
login and package writer groups.

#### Scenario: Resolve package writers

- **WHEN** Forgejo discovers its Vault users and package writers
- **THEN** the Images entity is eligible for package publication alongside the chart publisher
- **AND** this membership does not grant administrator or source writer access
