## ADDED Requirements

### Requirement: Workspace cleanup on shutdown

The project SHALL configure Bazel to remove the workspace output base on
shutdown and stop the server after four hours of inactivity.

#### Scenario: Idle workspace

- **WHEN** a project server has been idle for four hours
- **THEN** the server shuts down and removes its output base

#### Scenario: Explicit shutdown

- **WHEN** a developer runs `bazel shutdown` in the project
- **THEN** the output base disappears and the workspace sources remain
