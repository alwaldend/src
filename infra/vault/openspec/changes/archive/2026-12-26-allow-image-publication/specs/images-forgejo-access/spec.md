## ADDED Requirements

### Requirement: Images publication access

Vault SHALL expose the Images service entity to the existing Forgejo
login and package writer groups.

#### Scenario: Resolve package writers

- **WHEN** Forgejo discovers its Vault users and package writers
- **THEN** the Images entity is eligible for package publication alongside the chart publisher
- **AND** this membership does not grant administrator or source writer access
