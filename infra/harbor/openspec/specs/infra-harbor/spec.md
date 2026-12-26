# Harbor infrastructure specification

## Purpose

Describe the Harbor Vault AppRole, DC1 DNS and Talos setup roots. This
specification covers checked-in definitions.

## Requirements

### Requirement: Harbor AppRole and DNS ownership

Harbor SHALL keep its independent Vault AppRole and DNS Terraform roots.
The DNS root SHALL use the existing `src_infra_harbor` identity and backend
and declare only DC1 records. It SHALL preserve the registry and legacy
host records and provide a separate endpoint for the single-node cluster.

#### Scenario: Resolve the Kubernetes API from Flux

- **WHEN** a DC1 client resolves `api.harbor.alwaldend.com`
- **THEN** the alias targets `controlplane1.harbor.alwaldend.com`
- **AND** the node address differs from the registry address

#### Scenario: Inspect retained infrastructure

- **WHEN** a maintainer inspects the Harbor source packages
- **THEN** the AppRole and DNS roots are available independently
- **AND** Harbor deployment and registry configuration packages are absent
- **AND** the project describes central Flux as the future owner of the Harbor release

### Requirement: Single-node Talos provisioning

Harbor SHALL use the shared Talos module to provision a single schedulable
control plane on XCP-ng under the Harbor AppRole. Setup SHALL use dedicated
state and store cluster credentials in Harbor's Vault namespace. Workload
delivery SHALL remain separate from this Terraform root.

#### Scenario: Bootstrap the Harbor node

- **WHEN** the setup root provisions the cluster
- **THEN** the node uses the Harbor control-plane A record and the API uses the Harbor API alias on TCP 6443
- **AND** setup creates no worker or application release

#### Scenario: Restrict cluster administration

- **WHEN** Kubernetes accepts administrative requests
- **THEN** the API firewall admits only the node, its pod network, dev1 and the Flux node
- **AND** the Vault administrator binding grants cluster administration to the Harbor administrators group

### Requirement: Authenticate the Flux deployer

Harbor SHALL opt into the shared Talos module's Flux administrator binding
alongside Vault administrator authentication.

#### Scenario: Prepare Harbor for reconciliation

- **WHEN** Harbor setup reads the Flux issuer
- **THEN** the Harbor AppRole has read access only to the separate public issuer record in Flux's Vault subtree
- **AND** the Harbor audience and Harbor deployment account are required
- **AND** only the mapped Harbor deployer receives the Flux cluster-admin grant on Harbor
- **AND** Harbor setup installs no registry release
