# zenbook-firmware Specification

## Purpose

Provide Linux firmware for the Snapdragon X2 Elite ASUS Zenbook A14 UX3407NA.

## Requirements

### Requirement: UX3407NA firmware module

The Nix project SHALL expose `nixosModules.asus_zenbook_a14_ux3407na`
for use by NixOS systems and images.

#### Scenario: Install firmware

- **WHEN** a NixOS configuration imports the module
- **THEN** its firmware tree includes the verified ASUS audio and compute DSP files, video firmware, Wi-Fi board data and Bluetooth files
- **AND** Linux firmware supplies the Wi-Fi runtime, audio topology and platform firmware

#### Scenario: Start the system

- **WHEN** NixOS builds the initial ramdisk
- **THEN** it includes the board files and QCC2072 wireless runtime
- **AND** the module preserves other firmware selected by the consumer
