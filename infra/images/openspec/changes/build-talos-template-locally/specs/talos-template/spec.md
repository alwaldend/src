## ADDED Requirements

### Requirement: Local NoCloud template

The XCP-ng Talos importer SHALL consume the amd64 NoCloud disk assembled by Bazel with the pinned Xen guest agent.

#### Scenario: Prepare an import

- **WHEN** an operator builds the Talos import target
- **THEN** its input is the locally assembled compressed raw disk
- **AND** the build requires no Image Factory disk or live Xen Orchestra session
