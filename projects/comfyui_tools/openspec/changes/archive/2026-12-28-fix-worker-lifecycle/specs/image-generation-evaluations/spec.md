## ADDED Requirements

### Requirement: Resolved worker compatibility

Reuse checks SHALL depend on the resolved installation of the selected profile and SHALL ignore formatting and settings that do not affect that installation.

#### Scenario: Equivalent configuration

- **WHEN** only formatting or an unrelated profile changes
- **THEN** the retained installation is eligible for reuse
