## ADDED Requirements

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
