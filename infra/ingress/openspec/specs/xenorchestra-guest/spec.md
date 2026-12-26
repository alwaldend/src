# xenorchestra-guest Specification

## Purpose

Define the Xen Orchestra guest configuration for LAN ingress during module adoption.

## Requirements

### Requirement: Guest memory range

The LAN ingress guest SHALL use a dynamic range of 1 to 2 GiB.

#### Scenario: Adopt a running guest

- **WHEN** the existing VM moves to the shared module
- **THEN** the maximum stays unchanged and the dynamic minimum is half the maximum
