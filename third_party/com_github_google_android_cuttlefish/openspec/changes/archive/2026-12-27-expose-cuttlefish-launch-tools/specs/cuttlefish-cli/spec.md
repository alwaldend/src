## ADDED Requirements

### Requirement: Cuttlefish launch helpers

Bazel SHALL expose the launch helpers from the same package as the client.

#### Scenario: Stage device inputs

- **WHEN** GrapheneBook requests the launch tools
- **THEN** it receives the pinned input and allocation executables without installation
