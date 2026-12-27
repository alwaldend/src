## ADDED Requirements

### Requirement: Cuttlefish client

GrapheneBook SHALL provide a runnable CLI independently of the Android build.

#### Scenario: Inspect available commands

- **WHEN** a developer runs the client with `help` on Linux x86-64
- **THEN** the CLI lists the command to create an instance group
- **AND** the client target requires neither guest images nor the Android checkout
