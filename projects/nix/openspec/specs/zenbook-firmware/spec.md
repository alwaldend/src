# zenbook-firmware Specification

## Purpose

Provide Linux firmware and a manual BIOS update for the Snapdragon X2 Elite
ASUS Zenbook A14 UX3407NA.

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

### Requirement: UX3407NA BIOS update

The flake SHALL provide the verified ASUS BIOS capsule as a separate
package for manual updates.

#### Scenario: Prepare a USB update

- **WHEN** a user builds `asus_zenbook_a14_ux3407na_bios` on x86-64 or ARM64 Linux
- **THEN** the output matches the original UX3407NA capsule from the pinned ASUS package byte for byte
- **AND** the build leaves the laptop firmware and removable media unchanged
