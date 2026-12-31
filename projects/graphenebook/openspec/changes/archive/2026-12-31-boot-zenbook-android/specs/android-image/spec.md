## ADDED Requirements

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
