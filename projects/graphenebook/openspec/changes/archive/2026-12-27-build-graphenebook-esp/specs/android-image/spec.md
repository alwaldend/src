## ADDED Requirements

### Requirement: Desktop EFI System Partition

GrapheneBook SHALL build a reproducible x86-64 EFI System Partition
independently of the other Android images.

#### Scenario: Build the partition

- **WHEN** a developer builds `:esp` on Linux x86-64
- **THEN** Bazel produces a 16 MiB FAT16 image
- **AND** `EFI/BOOT/BOOTX64.EFI` contains the locked x86-64 GBL
- **AND** `EFI/BOOT/prebuilt-info.txt` contains its matching metadata
