# xenorchestra-vm Specification

## Purpose

Provide consistent compute, memory and disk settings for XCP-ng guests.

## Requirements

### Requirement: Template VM defaults

The module SHALL provision a template VM with two vCPUs, a 20 GiB boot disk,
automatic power-on, running state and a 20-minute create timeout by default.
It SHALL preserve caller network settings and disk order.

#### Scenario: Attach a cache disk

- **WHEN** a caller supplies a data disk in a separate repository
- **THEN** the boot disk comes first and the cache uses the supplied repository

### Requirement: Bounded dynamic memory

The module SHALL default to 4096 MiB maximum RAM and a minimum of half the
maximum rounded up to whole MiB. It SHALL reject nonpositive, fractional or
inverted limits and allow a fixed allocation.

#### Scenario: Use a smaller guest

- **WHEN** the caller only sets the maximum to 2048 MiB
- **THEN** the provider receives dynamic bounds of 1 and 2 GiB in bytes

#### Scenario: Use fixed RAM

- **WHEN** the caller supplies equal limits
- **THEN** the provider receives identical minimum and maximum byte counts
