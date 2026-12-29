## MODIFIED Requirements

### Requirement: Local Talos disk

The project SHALL build a cacheable amd64 NoCloud disk under its Talos
package independently of guest configuration and credentials.

#### Scenario: Build the disk

- **WHEN** a developer builds `//projects/kubernetes_desktop/talos:disk`
- **THEN** the standard image action produces a compressed NoCloud disk
- **AND** changing guest settings does not require rebuilding the disk

### Requirement: Disposable QEMU boot

The project SHALL generate one private NoCloud seed with fresh credentials
and the complete machine settings at launch. QEMU SHALL attach the seed
read-only and discard it and the writable disk on exit.

#### Scenario: First boot without a display server

- **WHEN** a developer runs `//projects/kubernetes_desktop:qemu` headlessly
- **THEN** QEMU receives only the disk and launch flags
- **AND** Talos loads its configuration exclusively from NoCloud
- **AND** the serial console shows the configured hostname, VirtIO GPU and healthy API
- **AND** the seed contains both desktop device rules and permits single-node scheduling

#### Scenario: Invalid machine settings

- **WHEN** configuration generation fails
- **THEN** the launcher stops before booting QEMU and removes temporary files
