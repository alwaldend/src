# Flux infrastructure specification

## Purpose

Define the Flux cluster, DNS, Vault identities, issuer metadata and operator bootstrap.

## Requirements

### Requirement: Standalone Flux DNS management

The Flux infrastructure project SHALL expose its site-local DNS declarations
through a standalone Terraform package authenticated with the existing
`src_infra_flux` Vault AppRole and its dedicated DNS state backend. The
project SHALL manage the Flux-specific AppRoles, policies, identity groups,
PKI, OIDC, and Transit configuration from a separate local root.

#### Scenario: Select the Flux DNS package

- **WHEN** a maintainer selects the Flux DNS Terraform package
- **THEN** it consumes the existing Flux DNS declaration and uses the
  component AppRole and DNS backend
- **AND** no Flux VM, host deployment, or cluster reconciliation package
  is required

#### Scenario: Reconcile a shared grant

- **WHEN** shared Vault reconciles a Forgejo, Harbor, or global grant for Flux
- **THEN** it resolves the Flux identities by their Vault names
- **AND** the Flux AppRole root owns the identities and component policies

### Requirement: Single-node Flux cluster

The Flux setup root SHALL provision a single schedulable XCP-ng control
plane with the shared Talos module using the Flux setup backend.

#### Scenario: Bootstrap without an existing Kubernetes login

- **WHEN** an operator selects the Flux setup root
- **THEN** it uses the control plane address and API endpoint from Flux DNS without a worker
- **AND** the VM has two vCPUs and a 2–4 GiB memory range
- **AND** the node trusts the Forgejo registry and accepts Vault OIDC with the Flux administrator group binding
- **AND** the API allowlist uses the node, pod network, deployment, Vault, monitoring, private gateway and registered target node addresses
- **AND** the module publishes the client credentials and Kubernetes CA at the Flux Vault path

### Requirement: Remote deployment identities

Cluster setup SHALL publish the public issuer metadata independently of the Flux deployment. Client subnets and issuer discovery authentication SHALL remain configured on the API. Setup SHALL NOT install workload identities or authorize anonymous discovery through RBAC.

#### Scenario: Register Harbor

- **WHEN** Harbor remains registered without a Flux installation
- **THEN** the issuer record contains only the endpoint, source address and public Kubernetes CA
- **AND** the Flux cluster skips trust in itself
- **AND** no workload release provisions the Harbor deployer or grants discovery access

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
