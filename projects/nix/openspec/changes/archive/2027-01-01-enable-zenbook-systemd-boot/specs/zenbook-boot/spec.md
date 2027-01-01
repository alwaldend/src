## ADDED Requirements

### Requirement: Zenbook UEFI boot

The UX3407NA module SHALL enable systemd-boot and pass the pinned
device tree to Linux.

#### Scenario: Configure an ARM64 system

- **WHEN** a system imports the module without additional bootloader settings
- **THEN** NixOS selects systemd-boot and includes the kernel's UX3407NA device tree in its boot specification
