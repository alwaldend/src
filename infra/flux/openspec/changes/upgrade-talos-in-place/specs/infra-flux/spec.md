## ADDED Requirements

### Requirement: In-place Talos patch upgrades

Flux SHALL apply routine Talos patches through the Talos API without replacing VMs, disks or the cluster identity.

#### Scenario: Advance a release

- **WHEN** an operator selects a newer patch and runs the upgrade
- **THEN** the control plane upgrades before the worker
- **AND** the cluster must be healthy and the expected OS and guest agent present before continuing

#### Scenario: Check or retry

- **WHEN** the operator checks the deployment or retries a partial upgrade
- **THEN** a check changes no nodes and a retry skips current nodes
- **AND** incompatible versions and downgrades stop before mutation

#### Scenario: Refresh a boot template

- **WHEN** only the selected NoCloud template changes
- **THEN** existing VMs retain their disks and new VMs use the new template

#### Scenario: Select a local installer

- **WHEN** a patch is applied
- **THEN** both nodes use the locally built Forgejo installer pinned by the Images project

#### Scenario: Select credentials for the cluster

- **WHEN** the setup root publishes management access
- **THEN** the write-only KV payload contains the Talos CA, client certificate and key and the Kubernetes CA
- **AND** the cluster declaration supplies public endpoints to provisioning, workloads and the upgrade command
