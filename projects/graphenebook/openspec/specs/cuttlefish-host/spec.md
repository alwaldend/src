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

### Requirement: Disposable development desktop

GrapheneBook SHALL provide a manual Linux x86-64 launch target that uses
the desktop images, host archive and pinned Cuttlefish tools.

#### Scenario: Start a fresh guest

- **WHEN** a developer launches the desktop on a supported host
- **THEN** the guest uses host Lavapipe and Skia OpenGL
- **AND** the launcher completes device and interactive user setup without a PIN
- **AND** the developer can open Settings and use windowed apps

#### Scenario: End a session

- **WHEN** the session ends or guest preparation fails
- **THEN** the launcher releases the device and temporary state
- **AND** the build outputs, other devices and host configuration remain unchanged

### Requirement: Development network selection

The launcher SHALL provide outbound network access by default through host
`pasta` and retain a fully offline launch option.

#### Scenario: Launch with networking

- **WHEN** a developer launches a session with the networking prerequisites
- **THEN** Android apps and the viewer have outbound connectivity
- **AND** the launcher forwards no ports onto the host
- **AND** the virtual interfaces disappear with the session

#### Scenario: Launch offline

- **WHEN** a developer passes `--offline` before an optional client command
- **THEN** the guest and viewer use only local communication
- **AND** the launch requires neither `pasta` nor a TUN device
