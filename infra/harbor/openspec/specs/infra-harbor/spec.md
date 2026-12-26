# Harbor infrastructure specification

## Purpose

Describe the Harbor Vault AppRole and DNS roots. This specification covers
checked-in definitions.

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
