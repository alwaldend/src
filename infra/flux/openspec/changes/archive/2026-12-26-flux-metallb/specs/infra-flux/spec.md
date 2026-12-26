## ADDED Requirements

### Requirement: MetalLB ingress and certificate controllers

Flux SHALL install cert-manager, MetalLB and Traefik using pinned charts
and images mirrored in Forgejo. Terraform SHALL prepare the dedicated
privileged MetalLB namespace before installing MetalLB and its CRDs,
then configure the L2 pool before installing Traefik.

#### Scenario: Apply the workload root

- **WHEN** an operator applies the workload Terraform root
- **THEN** Terraform installs cert-manager with its CRDs and a non-root Traefik Deployment
- **AND** only the dedicated MetalLB namespace receives the privileged enforcement label

#### Scenario: Advertise the private ingress address

- **WHEN** the Flux workload root installs MetalLB on the single control plane
- **THEN** its speaker can announce the DC1 ingress A record's address despite the node exclusion label
- **AND** the pool contains only this address and permits only the Traefik namespace
- **AND** the node and Kubernetes API retain their own address

#### Scenario: Serve HTTPS under normal pod security

- **WHEN** the public gateway connects to the dedicated address on TCP 443
- **THEN** the LoadBalancer Service forwards to non-root Traefik on port 8443
- **AND** Traefik uses a regular Deployment without host ports, NodePorts or privileged enforcement

## REMOVED Requirements

### Requirement: Terraform ingress and certificate controllers

**Reason** A dedicated service IP replaces the host port and its admission exception.
**Migration** Use the MetalLB ingress and certificate controllers requirement.

### Requirement: Traefik namespace ownership

**Reason** Traefik no longer needs a host port exception.
**Migration** Use the regular release namespace and reserve privileged enforcement for MetalLB.
