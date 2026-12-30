## ADDED Requirements

### Requirement: MetalLB on the Flux cluster

The platform sync SHALL install MetalLB from local manifests and reconcile the Layer 2 pool after the installation is ready.

#### Scenario: Install on a single control plane

- **WHEN** the Flux cluster reconciles the installation
- **THEN** the speaker can announce on the excluded control plane without memberlist gossip
- **AND** the cluster uses the platform Git source and waits for MetalLB before configuring addresses

#### Scenario: Reserve the ingress IP

- **WHEN** a Service requests the ingress address
- **THEN** the pool allows explicit requests only from the Traefik namespace and contains only the address reserved by Flux DNS
- **AND** the Layer 2 advertisement selects only this pool
