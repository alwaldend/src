# xenorchestra-guest Specification

## Purpose

Define the Xen Orchestra guest configuration for Grafana during module adoption.

## Requirements

### Requirement: Guest memory range

The Grafana guest SHALL use a dynamic range of 1 to 4 GiB.

#### Scenario: Adopt a running guest

- **WHEN** the existing VM moves to the shared module
- **THEN** the maximum stays at 4096 MiB and the dynamic minimum is 1024 MiB
