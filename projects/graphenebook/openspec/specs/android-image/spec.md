# android-image Specification

## Purpose

GrapheneBook developers can produce generic and Cuttlefish desktop x86-64 images
and an ARM64 Android USB image for the Zenbook from the locked checkout.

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

### Requirement: Direct QEMU boot

GrapheneBook SHALL provide a companion GPT and a QEMU launcher for the
x86-64 desktop disk.

#### Scenario: Build persistent settings

- **WHEN** a developer builds `:persistent_disk`
- **THEN** the disk contains uboot_env, vbmeta, frp and bootconfig
- **AND** Android Verified Boot can verify the environment and boot settings with the pinned development key
- **AND** the build is independent of Android compilation

#### Scenario: Start QEMU

- **WHEN** a developer runs `:qemu` with KVM, a Rutabaga-capable QEMU and Lavapipe on Linux x86-64
- **THEN** the pinned firmware boots from the desktop disk with the companion disk at its configured PCI address
- **AND** the launcher provides a serial console and leaves both Bazel outputs unchanged
- **AND** the guest reaches GrapheneOS setup in an SDL window unless running headless

### Requirement: QEMU PC profile

GrapheneBook SHALL provide a separate Linux x86-64 Q35 launcher with
UEFI firmware, one NVMe drive, USB input, VGA and isolated Ethernet.

#### Scenario: Exercise EFI boot

- **WHEN** a developer runs `:qemu_pc` with QEMU and KVM
- **THEN** the PC enters the pinned firmware's UEFI shell with a blank NVMe drive
- **AND** the launcher needs neither Android compilation nor Cuttlefish host services

#### Scenario: Try local media

- **WHEN** a developer supplies a raw disk image or a bootable USB image
- **THEN** the VM uses those images and boots USB first when both are supplied
- **AND** guest writes to storage and firmware variables are discarded on exit

### Requirement: PC early serial diagnostics

GrapheneBook SHALL provide an opt-in desktop disk that enables early Linux
serial output on the Q35 PC using the existing desktop build.

#### Scenario: Diagnose startup

- **WHEN** a developer attaches `:serial_disk` as NVMe using `:qemu_pc`
- **THEN** the terminal shows the early kernel console and Android first-stage diagnostics
- **AND** both boot slots contain the same development-signed image with the original kernel and rollback index
- **AND** the original desktop images and the ordinary disk remain unchanged

### Requirement: Fastboot over TCP on the PC

GrapheneBook SHALL provide opt-in TCP access to GBL Fastboot on the
disposable Q35 PC through a host loopback listener.

#### Scenario: Query the bootloader

- **WHEN** a developer starts `:qemu_pc` with Android boot media and `--fastboot`
- **THEN** the guest enters Fastboot automatically and the launcher reports a local client endpoint
- **AND** a standard Fastboot client can make successive queries before Linux boots
- **AND** the guest remains isolated and changes to its disks are discarded

#### Scenario: Port ownership

- **WHEN** Fastboot is disabled or its session ends
- **THEN** the launcher has no Fastboot listener
- **AND** a requested port that is already in use causes startup to fail without replacing its listener

### Requirement: Single-disk PC boot configuration

GrapheneBook SHALL provide a PC disk with development-signed boot images
that identify their own GPT partitions and supply the desktop settings
without a companion disk.

#### Scenario: Mount the desktop on NVMe

- **WHEN** the developer boots `:pc_disk` in the headless Q35 profile
- **THEN** first-stage init selects the desktop fstab and finds the NVMe disk by partition UUID
- **AND** Android mounts `/system` and starts second-stage init

#### Scenario: Preserve the boot chain

- **WHEN** the PC disk is assembled
- **THEN** both boot slots carry the shared Android settings and serial console arguments with the UUID of their respective GPT entry
- **AND** the kernel, rollback index, build properties and other desktop image inputs stay unchanged
- **AND** the builder rejects settings that cannot fit in the Android boot header

### Requirement: ARM64 Android USB boot

GrapheneBook SHALL provide a separate development image that boots
ARM64 Android userspace with the Zenbook kernel.

#### Scenario: Build Android for the Zenbook

- **WHEN** a developer requests the Android USB target on Linux x86-64
- **THEN** Bazel packages the Zenbook EFI kernel and device tree with ARM64 MiniDroid from the locked checkout
- **AND** the existing diagnostic USB remains independently buildable

#### Scenario: Boot in memory

- **WHEN** ARM64 EFI boots the image with a compatible device tree
- **THEN** Android init starts the MiniDroid userspace and reports boot completion
- **AND** the board reports readiness after Android boots with its service manager running, its log daemon ready and the virtual serial logger stopped
- **AND** the system and vendor images are read-only and user data is temporary
- **AND** the boot path does not install Android or mount the internal drive

### Requirement: ARM64 desktop development image

GrapheneBook SHALL build desktop Android userspace for ARM64 from the
locked GrapheneOS sources and package it for a Zenbook USB boot experiment.

#### Scenario: Build the ARM64 desktop

- **WHEN** a developer builds the ARM64 desktop target
- **THEN** the product includes the 64-bit ARM framework runtime, SystemUI and the desktop launcher
- **AND** the app set includes GrapheneOS Auditor, App Store and Setup Wizard

#### Scenario: Test desktop startup without installing

- **WHEN** a developer boots the desktop USB image with a compatible device tree
- **THEN** the Zenbook kernel starts Android using read-only system partitions and volatile data
- **AND** the boot test distinguishes framework startup from desktop readiness
- **AND** the diagnostic and MiniDroid images remain separate targets

### Requirement: Complete PC development boot

GrapheneBook SHALL boot its single NVMe desktop image through OVMF and
the pinned Android Generic Bootloader on a Q35 development VM.

#### Scenario: Android starts from one disk

- **WHEN** a developer starts the PC Android target with KVM and the supported graphics stack
- **THEN** Linux discovers the firmware ACPI tables and a wake-capable clock
- **AND** Android reports `sys.boot_completed=1` with no companion disk
- **AND** guest writes to disk and firmware variables are discarded on exit

#### Scenario: Preserve the other boot paths

- **WHEN** a developer boots the PC image in Fastboot or starts the original two-disk guest
- **THEN** the PC still offers the pinned GBL Fastboot service and the two-disk guest retains its original EFI loader and device layout

### Requirement: ARM64 desktop render device

GrapheneBook SHALL provide a render node for software graphics clients
on the ARM64 desktop without granting apps access to the primary DRM card.

#### Scenario: Boot with a virtual display

- **WHEN** the ARM64 desktop boots under QEMU with VKMS
- **THEN** the guest exposes a DRM render device to Android clients
- **AND** UI rendering threads can initialize the buffer mapper without denied access to the primary card
- **AND** Android keeps SELinux enforcing

### Requirement: First-run drawing on the ARM64 desktop

The experimental Zenbook USB guest SHALL draw its first-run Android
window on the EFI display while keeping app memory restrictions intact.

#### Scenario: First boot in QEMU

- **WHEN** the developer boots the ARM64 desktop with a fresh data partition and an EFI framebuffer
- **THEN** a visible Setup Wizard window finishes drawing after framework startup
- **AND** SELinux stays enforcing and the system UI avoids the SwiftShader crash loop
- **AND** the test captures the firmware display independently of Android and checks for the welcome screen

### Requirement: Zenbook desktop display and input

The experimental desktop USB image SHALL keep console writes off the
Android display after handoff and include the drivers for both built-in
HID-over-I²C devices.

#### Scenario: Android owns the firmware display

- **WHEN** Android presents Setup Wizard on the Zenbook panel
- **THEN** the Linux console uses the virtual framebuffer and the EFI boot console has retired

#### Scenario: Built-in input devices

- **WHEN** Linux probes the keyboard and touchpad from the board device tree
- **THEN** the kernel includes the Qualcomm GENI I²C controller, GPI DMA, HID-over-I²C and input event drivers without loading modules

### Requirement: Desktop setup without biometric sensors

The sensorless desktop SHALL offer Android's screen-lock picker after
Location services and allow the interactive administrator to finish setup.

#### Scenario: Advance past Location

- **WHEN** the user chooses Next on Location services
- **THEN** Android shows the credential picker without requesting biometric enrollment

#### Scenario: Choose whether to set a lock

- **WHEN** the user confirms the option to skip setting a lock
- **THEN** setup advances to the next page
- **AND** backing out of the picker without confirming returns to Location services

#### Scenario: Finish setup

- **WHEN** the first desktop administrator completes setup with a headless system user
- **THEN** both device provisioning and setup for the interactive user are complete

#### Scenario: Launcher on the software display

- **WHEN** the administrator finishes setup on a software canvas
- **THEN** SystemUI draws the underlying content without using the hardware ripple shader
- **AND** the launcher remains visible

### Requirement: Prebuilt Zenbook desktop image

GrapheneBook SHALL provide the pinned portable Zenbook desktop USB image
without requiring either GrapheneOS source checkout.

#### Scenario: Retrieve the prebuilt disk

- **WHEN** a developer builds the prebuilt target by name
- **THEN** the resulting disk matches the pinned SHA-256 digest
- **AND** the source-built image retains its own output path

#### Scenario: Select routine targets

- **WHEN** a developer builds, tests or fetches targets using `//...`
- **THEN** GrapheneBook does not request the prebuilt image
