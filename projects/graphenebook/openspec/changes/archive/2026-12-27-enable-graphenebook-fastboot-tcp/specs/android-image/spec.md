## ADDED Requirements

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
