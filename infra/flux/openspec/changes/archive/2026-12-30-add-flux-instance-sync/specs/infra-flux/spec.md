## MODIFIED Requirements

### Requirement: Flux Operator bootstrap

The [workload root](../../../tf/README.md) SHALL render one [bootstrap Kustomization](../../../bootstrap/kustomization.yaml) with the operator, public server CA and FluxInstance using the Kustomization provider and state independent of cluster setup.

#### Scenario: Install the bootstrap resources

- **WHEN** an administrator applies the workload root
- **THEN** it authenticates to the private API with a Vault-issued token and the cluster CA
- **AND** the namespace and CRDs precede the remaining resources
- **AND** the provider waits for the operator Deployment and CA ConfigMap before applying the FluxInstance

#### Scenario: Check the bootstrap boundary

- **WHEN** the local bootstrap is rendered
- **THEN** the root accounts for all its resources and uses the mirrored operator image
- **AND** it creates no Git credentials, ingress or remote deployment identity

## ADDED Requirements

### Requirement: Platform Git sync

The [FluxInstance](../../../bootstrap/instance.yaml) SHALL configure anonymous Forgejo HTTPS reads and reconcile the [platform sync root](../../../sync/kustomization.yaml) independently of bootstrap.

#### Scenario: Render the FluxInstance

- **WHEN** the bootstrap is built offline
- **THEN** it renders a public CA ConfigMap and one FluxInstance in `flux-system` using the mirrored release with source and Kustomize controllers
- **AND** the Kustomize controller rejects remote bases
- **AND** sync selects Forgejo `master` and `./infra/flux/sync` without a pull Secret
- **AND** source-controller mounts the public CA read-only alongside system trust

#### Scenario: Bootstrap the Git source

- **WHEN** the instance is applied
- **THEN** the operator manages the GitRepository and Flux Kustomization
- **AND** the platform sync path exists on the selected branch before activation and lists only resources intended for the hub
