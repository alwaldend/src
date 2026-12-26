## ADDED Requirements

### Requirement: Talos cluster on XCP-ng

The module SHALL create Talos NoCloud nodes through Xen Orchestra and
bootstrap one cluster using a caller-selected control plane.

#### Scenario: Provision independent node roles

- **WHEN** a caller supplies a control plane and workers
- **THEN** each VM has its own static address, machine configuration and three disks
- **AND** all nodes share the cluster identity and Kubernetes endpoint
- **AND** the module writes the client credentials and Kubernetes CA to the selected Vault KV v2 path without exporting credential outputs

#### Scenario: Validate topology

- **WHEN** the bootstrap node is missing or a worker, or node addresses collide
- **THEN** Terraform rejects the configuration before provisioning

#### Scenario: Advance the template

- **WHEN** the selected template changes
- **THEN** existing guests keep their disks and new guests use the new template
