## MODIFIED Requirements

### Requirement: Local Talos disk

The project's Talos package SHALL own the cacheable amd64 NoCloud disk
and all machine settings. Disk assembly SHALL remain credential-free.

#### Scenario: Build the disk

- **WHEN** a developer builds `//projects/kubernetes_desktop/talos:disk`
- **THEN** the public configuration is assembled from both Talos YAML files
- **AND** the image contains the public desktop device rules and hostname
- **AND** the build does not generate or consume cluster credentials

### Requirement: Disposable QEMU boot

The Talos package SHALL supply a private NoCloud seed with fresh credentials
for each invocation. The launcher SHALL attach it to a disposable guest
and discard the seed and guest writes on exit.

#### Scenario: First boot without a display server

- **WHEN** a developer runs `//projects/kubernetes_desktop:qemu` headlessly
- **THEN** the launcher needs only the disk and no configuration arguments
- **AND** Talos loads the embedded settings and read-only NoCloud seed
- **AND** the hostname, VirtIO GPU and healthy API are visible on the serial console
- **AND** the desktop rules and single-node scheduling remain in the final configuration

#### Scenario: Invalid machine settings

- **WHEN** configuration generation fails
- **THEN** the launcher stops before booting QEMU and removes temporary files
