## ADDED Requirements

### Requirement: ARM64 desktop render device

GrapheneBook SHALL provide a render node for software graphics clients
on the ARM64 desktop without granting apps access to the primary DRM card.

#### Scenario: Boot with a virtual display

- **WHEN** the ARM64 desktop boots under QEMU with VKMS
- **THEN** the guest exposes a DRM render device to Android clients
- **AND** UI rendering threads can initialize the buffer mapper without denied access to the primary card
- **AND** Android keeps SELinux enforcing
