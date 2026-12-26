# talos-disk-build Specification

## Purpose

Assemble Talos boot disks locally from versioned tools and system extensions.

## Requirements

### Requirement: Imager toolchain resolution

Bazel SHALL select the registered Talos imager for the execution platform.
Image targets SHALL select the guest architecture and extensions independently.

The repository SHALL register a digest-pinned default imager for Linux
x86-64 through the root module.

#### Scenario: Default imager

- **WHEN** a caller declares a disk without overriding the registered imager
- **THEN** the disk rule uses the imager pinned in `tools/talos/toolchains.json`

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

### Requirement: Offline installer assembly

The Talos image rule SHALL accept a local installer base and produce an OCI layout using the selected guest platform and extensions.

#### Scenario: Assemble an installer

- **WHEN** a caller supplies a single-platform installer base
- **THEN** imager runs offline with the declared base and extensions and exports an OCI image

### Requirement: Reusable patch upgrades

The Talos package SHALL derive node order and the optional CA from the provisioning cluster. The upgrade target SHALL use the installer inventory for the registry, the named layouts for extension checks and the shared client tools.

#### Scenario: Another cluster uses a different registry

- **WHEN** a caller supplies a matching installer and no private CA or required extensions
- **THEN** the check verifies the pending digest without modifying any nodes
- **AND** explicit apply upgrades control planes before workers without patching registry trust

#### Scenario: Implicit registry

- **WHEN** an installer omits the registry
- **THEN** the command stops before contacting any node

#### Scenario: Discover the upgrade targets

- **WHEN** a caller checks or applies a patch
- **THEN** the tool SHALL use authenticated Talos membership for addresses and preserve the declared order
- **AND** missing, extra or duplicate members, role mismatches and ambiguous addresses SHALL stop the operation before mutation
- **AND** the tool SHALL recheck membership after each reboot and stop on address changes

#### Scenario: Select the client at runtime

- **WHEN** the command starts with injected Talos credentials
- **THEN** it SHALL assemble only the selected context in memory and provide it to talosctl on stdin
- **AND** missing credentials SHALL stop the command without consulting the host configuration
