## MODIFIED Requirements

### Requirement: Local Talos disk

The project SHALL export a self-contained amd64 Talos disk containing its
single-node control plane configuration and desktop device rules.

#### Scenario: Build the disk

- **WHEN** a developer runs `//projects/kubernetes_desktop:disk` with a new output path
- **THEN** the resulting private raw disk boots with the project configuration
- **AND** the guest requires no seed drive, configuration server or launcher

### Requirement: Disposable QEMU boot

The QEMU target SHALL boot a fresh instance of the same disk with isolated
networking and discard its contents on exit.

#### Scenario: First boot without a display server

- **WHEN** a developer runs `//projects/kubernetes_desktop:qemu` headlessly on a supported host
- **THEN** Talos loads the embedded configuration, sets the hostname and starts its API
- **AND** the VirtIO GPU initializes
- **AND** exiting QEMU removes the temporary disk

#### Scenario: Invalid machine settings

- **WHEN** configuration generation fails
- **THEN** the launcher stops before booting QEMU and removes temporary files
