# Helm ingress modules

## Purpose

Share MetalLB layer 2 and Traefik HTTPS deployments across clusters.

## Requirements

### Requirement: Install MetalLB for a cluster

`helm_metallb` SHALL install the dedicated namespace, pinned chart with
CRDs and opt-in layer 2 pool in order using the caller's Helm provider.

#### Scenario: Configure a multi-node cluster

- **WHEN** a caller supplies reserved addresses and eligible namespaces
- **THEN** the pool uses only those addresses and namespaces
- **AND** speakers respect node exclusions and use memberlist by default

#### Scenario: Configure a single control plane

- **WHEN** the caller enables single-node mode
- **THEN** the speaker ignores the exclusion label and disables memberlist

### Requirement: Request an HTTPS ingress address

`helm_traefik` SHALL install a pinned Traefik chart and expose the requested
address through a LoadBalancer Service in the caller's namespace.

#### Scenario: Install Traefik after the pool

- **WHEN** the caller supplies a reserved IP and mirrored image
- **THEN** the Service requests that IP from MetalLB for HTTPS only
- **AND** the release uses neither host ports nor NodePort allocation
