## MODIFIED Requirements

### Requirement: Recreated secure1 VM

The owner SHALL provision secure1 using its own XO identity and backend
with 8 CPUs, 4–16 GiB of dynamic RAM and a 500 GiB boot disk. It SHALL use
the canonical DNS address and hostname and keep the worker's cache on its
dedicated disk.

#### Scenario: Inspect secure1 provisioning

- **WHEN** a maintainer inspects the development VM definition
- **THEN** infra/dev owns the secure1 VM and its separate boot and cache disks
- **AND** the legacy VM and deployment identity are absent
- **AND** the guest has a 4096 MiB minimum and a 16384 MiB maximum
