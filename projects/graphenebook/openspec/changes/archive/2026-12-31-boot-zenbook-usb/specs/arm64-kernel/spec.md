## ADDED Requirements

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
