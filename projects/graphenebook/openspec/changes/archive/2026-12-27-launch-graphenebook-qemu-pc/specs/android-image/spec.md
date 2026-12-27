## ADDED Requirements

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
