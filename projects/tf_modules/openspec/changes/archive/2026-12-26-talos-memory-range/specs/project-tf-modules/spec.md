## ADDED Requirements

### Requirement: Talos VM memory limits

The Talos module SHALL accept an optional minimum memory per node and
keep the existing maximum and fixed RAM defaults.

#### Scenario: Request ballooning selectively

- **WHEN** a caller supplies a lower `memory_min_gib` on one node
- **THEN** the seeded VM receives that minimum and the `memory_gib` maximum in MiB
- **AND** other nodes without a minimum retain fixed memory at their own maximum

#### Scenario: Reject invalid bounds

- **WHEN** the requested minimum is below 1 GiB or above the maximum
- **THEN** Terraform rejects the configuration before provisioning
