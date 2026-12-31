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

### Requirement: Zenbook USB diagnostics

GrapheneBook SHALL build a raw removable disk containing an EFI-bootable
ARM64 kernel, the Zenbook board DTB and a minimal diagnostic initramfs.

#### Scenario: Inspect the USB image

- **WHEN** a developer builds the Zenbook USB image
- **THEN** a GPT EFI System Partition contains the ARM64 fallback loader, the UX3407NA device tree and the initramfs
- **AND** the build does not require the Android desktop image or a physical drive

#### Scenario: Boot the diagnostic environment

- **WHEN** compatible ARM64 UEFI firmware boots the image with Secure Boot disabled
- **THEN** the kernel loads the device tree and initramfs from the volume
- **AND** init reports the board, Binder availability and NVMe discovery without mounting internal disks

### Requirement: Diagnose loss of the Zenbook display

The Zenbook diagnostic image SHALL skip late shutdown of unused clocks
and power domains and signal completion even when the display goes dark.

#### Scenario: Preserve the firmware display resources during boot

- **WHEN** the Zenbook kernel reaches late initialization
- **THEN** it skips the unused clock and power domain shutdown passes

#### Scenario: Signal that USB diagnostics completed

- **WHEN** the diagnostic init finishes reporting results, including any errors
- **THEN** it announces a restart and requests a system reboot after 20 seconds
- **AND** if the request fails, it reports the error and keeps PID 1 alive

#### Scenario: Keep a kernel panic distinct from the timed restart

- **WHEN** the Zenbook diagnostic kernel panics
- **THEN** its panic handler does not automatically reboot the machine

### Requirement: Awake Android alarm on the Zenbook

The MiniDroid USB kernel SHALL support Android init's boot-time alarm
without taking ownership of the firmware alarm or relying on QEMU's RTC.

#### Scenario: Android starts without a hardware alarm

- **WHEN** the developer boots the ARM64 Android USB with no hardware RTC driver for QEMU's PL031
- **THEN** the kernel registers a software alarm source and Android reaches the service readiness marker

#### Scenario: Preserve the other kernel profiles

- **WHEN** the developer builds the generic or diagnostic kernel
- **THEN** the kernel does not include the software RTC test driver
