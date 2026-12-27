## ADDED Requirements

### Requirement: Select the Terraform launcher independently

Terraform rules and command maps SHALL accept an optional launcher executable
and default to the bundled runner. Launcher selection SHALL preserve the
invocation configuration, Terraform CLI and provider inputs.

#### Scenario: Wrapped operation

- **WHEN** a caller supplies a launcher to a wrapped command map
- **THEN** the inner invocation runs that launcher with its runfiles and generated configuration
- **AND** the caller's wrapper receives the same invocation arguments and data as before

#### Scenario: Default operation

- **WHEN** a caller omits the launcher
- **THEN** the rule uses the bundled runner without depending on the enclosing repository's cache
