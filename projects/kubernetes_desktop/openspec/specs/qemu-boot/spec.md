# qemu-boot Specification

## Purpose

Provide a repeatable local boot of the Kubernetes Desktop base image before adding a graphical session.

## Requirements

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

### Requirement: Configurable guest launch

The launcher SHALL read the VM resources, acceleration, GPU and network
policy from QEMU settings. The Talos generator SHALL take the API address
from that guest lease and apply the configured patches in order.

#### Scenario: Change a guest profile

- **WHEN** a developer changes the virtual hardware, DHCP start address or patch list
- **THEN** the next launch uses those values with the same base image
- **AND** the Kubernetes endpoint uses the first guest address

#### Scenario: Incomplete network policy

- **WHEN** a configuration omits the network isolation choice
- **THEN** the launcher rejects it before starting a guest
