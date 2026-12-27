# android-image Specification

## Purpose

GrapheneBook developers can produce generic and Cuttlefish desktop x86-64 images from the locked checkout.

## Requirements

### Requirement: Generic Android image

GrapheneBook SHALL provide an explicit Bazel build of the system and verified boot metadata images.

#### Scenario: Build the selected product

- **WHEN** a developer requests the image target on Linux x86-64
- **THEN** Soong executes the product build for the same configuration as the graph
- **AND** Bazel publishes system.img and vbmeta.img under target/product/generic_x86_64

#### Scenario: Inconsistent verified boot images

- **WHEN** the system image is signed by a different key from the chained descriptor in vbmeta
- **THEN** the image test fails

### Requirement: Android boot image

GrapheneBook SHALL package the locked x86-64 Android kernel as a version 4
development boot image independently of the system image build.

#### Scenario: Build the kernel partition

- **WHEN** a developer builds the boot target on Linux x86-64
- **THEN** unpacking boot.img recovers the pinned emulator kernel byte for byte
- **AND** the image carries no ramdisk

### Requirement: Desktop virtual device images

GrapheneBook SHALL offer a separate Linux x86-64 build of the locked
`aosp_cf_x86_64_desktop-trunk_staging-userdebug` product.

#### Scenario: Request desktop images

- **WHEN** a developer builds the desktop target
- **THEN** the driver selects the Cuttlefish desktop configuration
- **AND** Bazel declares the device metadata, boot, dynamic partition, user data and verified boot images for that product
- **AND** the existing generic system and standalone kernel targets remain independent

### Requirement: Desktop EFI System Partition

GrapheneBook SHALL build a reproducible x86-64 EFI System Partition
independently of the other Android images.

#### Scenario: Build the partition

- **WHEN** a developer builds `:esp` on Linux x86-64
- **THEN** Bazel produces a 16 MiB FAT16 image
- **AND** `EFI/BOOT/BOOTX64.EFI` contains the locked x86-64 GBL
- **AND** `EFI/BOOT/prebuilt-info.txt` contains its matching metadata

### Requirement: Desktop disk

GrapheneBook SHALL assemble a reproducible raw GPT disk from the desktop
images and EFI System Partition on Linux x86-64.

#### Scenario: Assemble the disk

- **WHEN** a developer builds `:disk`
- **THEN** the disk contains the ESP first, matching A/B boot and verified boot partitions, expanded super and userdata, and blank misc and metadata
- **AND** both GPT copies describe the same 19 partitions
- **AND** the original images remain unchanged

#### Scenario: Invalid desktop inputs

- **WHEN** a required image is missing or sparse expansion fails
- **THEN** the action fails without publishing a disk
