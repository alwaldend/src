# zenbook-live-iso Specification

## Purpose

Provide a temporary NixOS console for testing the ASUS Zenbook A14 UX3407NA from USB.

## Requirements

### Requirement: Boot the Zenbook live system

The flake SHALL build an ARM64 live ISO from the locked Zenbook module.

#### Scenario: Start from removable media

- **WHEN** UEFI boots the image on a compatible UX3407NA with unsigned boot allowed
- **THEN** systemd-boot loads the module's kernel, initrd and device tree
- **AND** NixOS starts a local console with a temporary root and a read-only store image
- **AND** boot requires no installed system and leaves internal storage unmounted

#### Scenario: Discover the live drive before mounting it

- **WHEN** the kernel takes over USB from UEFI
- **THEN** the initrd provides drivers for both USB repeater types in the UX3407NA device tree
- **AND** the live image can proceed without waiting for TPM devices

#### Scenario: Allow native modesetting

- **WHEN** systemd-boot starts the default unified kernel image
- **THEN** the embedded kernel command line allows native modesetting without a boot menu edit

#### Scenario: Limit the internal display link

- **WHEN** Linux reads the live image's embedded device tree
- **THEN** the internal eDP endpoint advertises only 1.62 and 2.7 Gbit/s per lane
- **AND** external display endpoints retain the kernel's link rates
