## ADDED Requirements

### Requirement: Boot disk capacity precision

The module SHALL accept positive boot disk capacities in GiB that represent
whole MiB and pass the exact size in bytes to Xen Orchestra.

#### Scenario: Adopt a disk with a fractional GiB capacity

- **WHEN** a caller sets the boot disk size to 5122 / 1024 GiB
- **THEN** the provider receives 5370806272 bytes

#### Scenario: Reject fractions of a MiB

- **WHEN** the requested capacity is not a whole number of MiB
- **THEN** the module rejects the input
