# approle-storage-repositories Specification

## Purpose

XCP-ng assigns each AppRole a dedicated SMB storage repository and gives its
Xen Orchestra user administrative access to that repository.

## Requirements

### Requirement: Delegate dedicated storage to every AppRole

The XCP-ng configuration SHALL provision a dedicated SMB repository for every member of the canonical Vault AppRole group. It SHALL include that repository in the corresponding resource set and grant XO Admin on the repository to the corresponding synchronized XO user.

#### Scenario: AppRole storage is provisioned

- **WHEN** the NAS export and synchronized XO identity exist and an operator applies the XCP-ng configuration
- **THEN** the AppRole SHALL administer its own repository
- **AND** existing resource-set template, network and storage grants SHALL remain available

#### Scenario: No synchronized XO user exists

- **WHEN** an AppRole has no synchronized XO user
- **THEN** its repository SHALL be provisioned and bound to its resource set
- **AND** the storage ACL SHALL be issued only after the matching user is available

#### Scenario: A repository already exists

- **WHEN** storage bootstrap finds a matching owned repository or an inconsistent object with the requested name
- **THEN** it SHALL reuse the matching repository or reject the conflicting object without modifying it
