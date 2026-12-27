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

### Requirement: Cuttlefish launch helpers

Bazel SHALL expose the launch helpers from the same package as the client.

#### Scenario: Stage device inputs

- **WHEN** GrapheneBook requests the launch tools
- **THEN** it receives the pinned input and allocation executables without installation

### Requirement: Bundled FAT tools

Bazel SHALL provide the mtools executable from the pinned Cuttlefish package.

#### Scenario: Build a FAT image

- **WHEN** GrapheneBook requests the FAT utility on Linux x86-64
- **THEN** it can invoke the bundled executable as `mtools` without installation

### Requirement: Android sparse image converter

Bazel SHALL expose simg2img from the pinned Cuttlefish archive.

#### Scenario: Expand an Android partition

- **WHEN** GrapheneBook requests the converter on Linux x86-64
- **THEN** it can expand Android sparse images without installing a package
