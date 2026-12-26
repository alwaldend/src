# forgejo-mirror-intent Specification

## Purpose

The repository catalog maps each Forgejo push mirror to a stable identity and
a dedicated Vault credential reference.

## Requirements

### Requirement: Shared mirror intent and identity

Each repository catalog file SHALL declare its native Forgejo destinations
under `forgejo.push_mirrors`. Each destination SHALL identify a username and
Vault credential reference.

#### Scenario: Add another Forgejo repository mirror

- **WHEN** the catalog declares a mirror and the corresponding repository entries
- **THEN** the mirror Terraform root declares a resource with a stable catalog key
- **AND** the bootstrap uses that destination's repository identity and dedicated Vault path

#### Scenario: Mirror to a separately managed GitLab instance

- **WHEN** the catalog marks a destination URL as Vault-provided
- **THEN** the mirror keeps a stable catalog key and uses its Vault record to resolve the clone URL
