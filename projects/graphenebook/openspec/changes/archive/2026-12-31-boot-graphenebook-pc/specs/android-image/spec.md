## ADDED Requirements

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
