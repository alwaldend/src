# cuttlefish-cli Specification

## Purpose

Provide a pinned Cuttlefish client to Linux x86-64 consumers in this repository.

## Requirements

### Requirement: Pinned client

Bazel SHALL verify the upstream package and expose the client as `cvd`.

#### Scenario: Resolve and run the tool

- **WHEN** a Linux x86-64 consumer requests the client
- **THEN** Bazel checks the package integrity and extracts the executable without running installation scripts
- **AND** the executable reports the pinned version when invoked with `version`
