## MODIFIED Requirements

### Requirement: Disposable QEMU boot

The QEMU target SHALL boot a disposable Talos control plane using project-owned
settings for single-node scheduling and desktop devices. Each launch SHALL
generate the machine credentials privately and remove them with the guest.

#### Scenario: First boot without a display server

- **WHEN** a developer runs `//projects/kubernetes_desktop:qemu` headlessly on a supported host
- **THEN** Talos loads the supplied machine configuration and starts its configured API
- **AND** the VirtIO GPU initializes
- **AND** exiting QEMU discards the seed and guest writes and preserves the build output

#### Scenario: Invalid machine settings

- **WHEN** Talos rejects a project patch during configuration generation
- **THEN** the launcher reports failure before starting QEMU and cleans up temporary files
