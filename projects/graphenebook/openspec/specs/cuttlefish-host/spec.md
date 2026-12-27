# cuttlefish-host Specification

## Purpose

GrapheneBook developers can build the Cuttlefish tools that accompany the
pinned Android desktop images on Linux x86-64.

## Requirements

### Requirement: Cuttlefish host archive

GrapheneBook SHALL provide a separate host package target using the desktop
product, release, variant and locked sources.

#### Scenario: Build the host tools

- **WHEN** a developer requests the host package on Linux x86-64
- **THEN** Soong builds `hosttar` without requesting the desktop images
- **AND** Bazel exports `cvd-host_package.tar.gz` with the launcher, virtual machine tools, ADB and desktop configuration

#### Scenario: Check the package

- **WHEN** a developer tests the host package
- **THEN** the test checks the extracted files and runs the packaged crosvm and ADB version commands without starting a virtual device

### Requirement: Cuttlefish client

GrapheneBook SHALL provide a runnable CLI independently of the Android build.

#### Scenario: Inspect available commands

- **WHEN** a developer runs the client with `help` on Linux x86-64
- **THEN** the CLI lists the command to create an instance group
- **AND** the client target requires neither guest images nor the Android checkout
