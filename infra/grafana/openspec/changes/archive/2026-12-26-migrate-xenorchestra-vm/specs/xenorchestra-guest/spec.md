## Purpose

Define the Xen Orchestra guest configuration for Grafana during module adoption.

## ADDED Requirements

### Requirement: Guest memory range

The Grafana guest SHALL use a dynamic range of 2 to 4 GiB.

#### Scenario: Adopt a running guest

- **WHEN** the existing VM moves to the shared module
- **THEN** the maximum stays unchanged and the dynamic minimum is half the maximum
