## ADDED Requirements

### Requirement: Workspace profile selection

Dev1 SHALL permit explicit selection of `:workspace` while keeping `host-bot` as the managed default.

#### Scenario: T3 Code starts an Auto turn

- **WHEN** T3 Code requests workspace writes
- **THEN** the managed profile allowlist accepts `:workspace`

#### Scenario: Client uses the default

- **WHEN** a client omits the profile
- **THEN** the managed default remains `host-bot`
