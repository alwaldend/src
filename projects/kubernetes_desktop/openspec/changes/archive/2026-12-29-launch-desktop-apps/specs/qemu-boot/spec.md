## ADDED Requirements

### Requirement: Hardware acceleration by default

The checked-in profile SHALL use KVM while retaining explicit TCG support.

#### Scenario: Select a CPU

- **WHEN** the default profile starts the guest
- **THEN** QEMU uses KVM and the host CPU
- **AND** selecting TCG uses an emulated CPU
