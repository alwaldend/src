## MODIFIED Requirements

### Requirement: Talos cluster on XCP-ng

The module SHALL create Talos NoCloud nodes through Xen Orchestra and
bootstrap one cluster using a caller-selected control plane.

#### Scenario: Provision independent node roles

- **WHEN** a caller supplies a control plane and workers
- **THEN** each VM has its own static address, machine configuration and four disks
- **AND** all nodes share the cluster identity and Kubernetes endpoint
- **AND** the module writes the client credentials and Kubernetes CA to the selected Vault KV v2 path without exporting credential outputs

#### Scenario: Isolate node storage by role

- **WHEN** a node is provisioned with the default layout
- **THEN** a 20 GiB system disk, a 32 GiB EPHEMERAL disk and a 16 GiB LOG disk keep logs separate from kubelet data
- **AND** a control plane receives a separate 20 GiB ETCD disk while a worker receives a 64 GiB CRI disk
- **AND** no data volume selector can select the system disk

#### Scenario: Validate topology

- **WHEN** the bootstrap node is missing or a worker, or node addresses collide
- **THEN** Terraform rejects the configuration before provisioning

#### Scenario: Advance the template

- **WHEN** the selected template changes
- **THEN** existing guests keep their disks and new guests use the new template
