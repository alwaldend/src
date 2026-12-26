## ADDED Requirements

### Requirement: Android boot image

GrapheneBook SHALL package the locked x86-64 Android kernel as a version 4
development boot image independently of the system image build.

#### Scenario: Build the kernel partition

- **WHEN** a developer builds the boot target on Linux x86-64
- **THEN** unpacking boot.img recovers the pinned emulator kernel byte for byte
- **AND** the image carries no ramdisk
