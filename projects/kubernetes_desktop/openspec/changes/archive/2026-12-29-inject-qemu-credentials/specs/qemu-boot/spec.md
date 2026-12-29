## MODIFIED Requirements

### Requirement: Local Talos disk

The project SHALL build a cacheable amd64 NoCloud disk with the public
desktop device rules and hostname, independent of cluster credentials.

#### Scenario: Build the disk

- **WHEN** a developer builds `//projects/kubernetes_desktop:disk`
- **THEN** the image action produces a compressed raw disk with the public settings
- **AND** the action does not generate or consume cluster credentials

### Requirement: Disposable QEMU boot

The QEMU target SHALL generate fresh credentials per invocation, supply
the complete single-node settings to a disposable copy of the cached disk
and discard private guest files on exit.

#### Scenario: First boot without a display server

- **WHEN** a developer runs `//projects/kubernetes_desktop:qemu` headlessly
- **THEN** Talos loads the embedded settings and the read-only NoCloud seed
- **AND** the host name, VirtIO GPU and healthy API are visible on the serial console
- **AND** the desktop rules and single-node scheduling remain in the final configuration

#### Scenario: Invalid machine settings

- **WHEN** configuration generation fails
- **THEN** the launcher stops before booting QEMU and removes temporary files
