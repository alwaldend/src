# android-image Specification

## Purpose

GrapheneBook developers can produce the generic x86-64 system and boot images from the locked checkout.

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
