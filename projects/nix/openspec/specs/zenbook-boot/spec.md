# zenbook-boot Specification

## Purpose

Share reproducible boot settings for the Snapdragon X2 Elite ASUS Zenbook A14 UX3407NA.

## Requirements

### Requirement: UX3407NA boot configuration

The Zenbook A14 NixOS module SHALL select a fixed ARM64 kernel,
board device tree and firmware from locked inputs.

#### Scenario: Build without a host channel

- **WHEN** a consumer builds the flake check with an empty Nix search path
- **THEN** the module selects Linux 7.4 and its UX3407NA device tree
- **AND** clock, USB, PCIe, NVMe, input and Wi-Fi drivers are available during early boot

#### Scenario: Include consumer additions

- **WHEN** a consumer requests extra early drivers and firmware
- **THEN** the initial ramdisk also includes those additions

### Requirement: Zenbook UEFI boot

The UX3407NA module SHALL enable systemd-boot and pass the pinned
device tree to Linux.

#### Scenario: Configure an ARM64 system

- **WHEN** a system imports the module without additional bootloader settings
- **THEN** NixOS selects systemd-boot and includes the kernel's UX3407NA device tree in its boot specification
