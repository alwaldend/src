## ADDED Requirements

### Requirement: Flux Operator bootstrap

The [workload root](../../../tf/README.md) SHALL install the local Flux Operator overlay using the Kustomization provider and state independent of cluster setup.

#### Scenario: Install the bootstrap resources

- **WHEN** an administrator applies the workload root
- **THEN** it authenticates to the private API with a Vault-issued token and the cluster CA
- **AND** the namespace and CRDs precede the remaining resources
- **AND** the provider waits for the operator Deployment

#### Scenario: Check the bootstrap boundary

- **WHEN** the local overlay is rendered for the root
- **THEN** the root accounts for all its resources and uses the mirrored operator image
- **AND** it creates no FluxInstance, Git sync, ingress or remote deployment identity
