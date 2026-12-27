## ADDED Requirements

### Requirement: Development network selection

The launcher SHALL provide outbound network access by default through host
`pasta` and retain a fully offline launch option.

#### Scenario: Launch with networking

- **WHEN** a developer launches a session with the networking prerequisites
- **THEN** Android apps and the viewer have outbound connectivity
- **AND** the launcher forwards no ports onto the host
- **AND** the virtual interfaces disappear with the session

#### Scenario: Launch offline

- **WHEN** a developer passes `--offline` before an optional client command
- **THEN** the guest and viewer use only local communication
- **AND** the launch requires neither `pasta` nor a TUN device
