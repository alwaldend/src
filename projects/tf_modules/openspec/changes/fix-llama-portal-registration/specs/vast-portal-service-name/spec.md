## ADDED Requirements

### Requirement: Vast portal service name

The shared rental module SHALL support an explicit display name for its primary portal entry and use the service identifier when no name is supplied.

#### Scenario: Register the native runtime

- **WHEN** Terraform renders the provider startup script
- **THEN** the primary portal entry uses the runtime display name and its existing port.
