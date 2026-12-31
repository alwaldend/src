# arm64-kernel Specification

## Purpose

GrapheneBook developers can build and inspect the generic ARM64 kernel
and the Zenbook kernel and device tree.

## Requirements

### Requirement: Build the ARM64 kernel from source

GrapheneBook SHALL provide a Linux x86-64 Bazel target that compiles the
ARM64 kernel from the source revision of the locked GrapheneOS release.

#### Scenario: Compile the development kernel

- **WHEN** a developer requests the ARM64 kernel
- **THEN** Bazel produces an uncompressed ARM64 Image with 4 KiB pages, EFI support and Android Binder
- **AND** the embedded kernel configuration and release are inspectable
- **AND** the build runs independently of the desktop product and its prebuilt boot image

#### Scenario: Reject an unrelated kernel

- **WHEN** the artifact test receives a different architecture or release
- **THEN** it fails

### Requirement: Zenbook kernel and device tree

GrapheneBook SHALL build an ARM64 kernel and a compiled device tree for the
ASUS Zenbook A14 UX3407NA using the locked GrapheneOS kernel with selected
upstream backports.

#### Scenario: Build the Zenbook artifacts

- **WHEN** a developer builds the Zenbook kernel target on Linux x86-64
- **THEN** the outputs include an EFI-capable Android kernel and a DTB for the UX3407NA
- **AND** the kernel includes the Glymur clock, pin control, interconnect and PCIe PHY drivers

#### Scenario: Reject a mismatched board

- **WHEN** the artifact check receives the generic kernel or a different device tree
- **THEN** the check fails
