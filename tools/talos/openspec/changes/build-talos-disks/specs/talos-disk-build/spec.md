## Purpose

Assemble Talos boot disks locally from versioned tools and system extensions.

## ADDED Requirements

### Requirement: Imager toolchain resolution

Bazel SHALL select the registered Talos imager for the execution platform.
Image targets SHALL select the guest architecture and extensions independently.

The ruleset SHALL provide and register a digest-pinned default imager
for Linux x86-64 in both the monorepo and the standalone release.

#### Scenario: Standalone defaults

- **WHEN** a consumer depends on the ruleset without configuring an imager
- **THEN** the disk rule uses the same pinned imager as the monorepo

#### Scenario: Consumer override

- **WHEN** the root module specifies a builder image, SHA-256 digest and execution platform through the extension
- **THEN** Bazel selects the configured imager without a consumer-defined toolchain

#### Scenario: Invalid builder selection

- **WHEN** a selection has a malformed digest, an unsupported platform or a duplicate platform
- **THEN** the extension rejects the configuration before disk assembly

#### Scenario: Shared builder

- **WHEN** an amd64 NoCloud disk and an arm64 metal disk use a Linux x86-64 executor
- **THEN** both disk targets use the same registered builder without specifying an imager
- **AND** each disk contains boot assets for its requested guest architecture

#### Scenario: Missing toolchain

- **WHEN** no compatible imager toolchain is registered
- **THEN** Bazel fails analysis before running the build

### Requirement: Offline disk assembly

The rule SHALL run the declared Talos imager without network access and
return one XZ-compressed raw disk for the selected platform and architecture.

#### Scenario: NoCloud with guest services

- **WHEN** a caller selects NoCloud on amd64 with the Xen guest agent
- **THEN** the imager incorporates that extension from its local OCI layout
- **AND** the output contains a partitioned Talos disk

#### Scenario: Unavailable build prerequisites

- **WHEN** an input is invalid or namespace creation is denied
- **THEN** the build fails without fetching a substitute disk or invoking a privileged runtime
