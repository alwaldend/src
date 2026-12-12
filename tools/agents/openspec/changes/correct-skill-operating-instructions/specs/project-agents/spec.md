## ADDED Requirements

### Requirement: Check routing against managed discovery

Repository quality checks SHALL compare skill routes with the discovery
declaration, including operations delegated to the OpenSpec integration.

#### Scenario: Change a skill name

- **WHEN** a discovered skill is renamed without updating its route
- **THEN** validation identifies both the missing and obsolete names

#### Scenario: Select a delegated operation

- **WHEN** an OpenSpec operation is available through the integration skill
- **THEN** validation checks its route there without requiring a second entry
  in the root table
