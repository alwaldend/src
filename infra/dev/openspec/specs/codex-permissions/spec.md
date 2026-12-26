# codex-permissions Specification

## Purpose

Dev1 lets Codex clients select granular approvals and workspace access while
retaining the managed default profile.

## Requirements

### Requirement: Workspace profile selection

Dev1 SHALL permit explicit selection of `:workspace` while keeping `host-bot` as the managed default.

#### Scenario: T3 Code starts an Auto turn

- **WHEN** T3 Code requests workspace writes
- **THEN** the managed profile allowlist accepts `:workspace`

#### Scenario: Client uses the default

- **WHEN** a client omits the profile
- **THEN** the managed default remains `host-bot`

### Requirement: Granular approval selection

Dev1 SHALL allow clients to select granular Codex approvals while retaining the existing approval policies and default permission profile.

#### Scenario: T3 Code requests granular approvals

- **WHEN** a thread selects granular approvals
- **THEN** Codex accepts the policy without requiring an access mode change
