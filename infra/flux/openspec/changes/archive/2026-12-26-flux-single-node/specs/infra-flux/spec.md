## ADDED Requirements

### Requirement: Single-node Flux cluster

The Flux setup root SHALL provision a single schedulable XCP-ng control
plane with the shared Talos module using the Flux setup backend.

#### Scenario: Bootstrap without an existing Kubernetes login

- **WHEN** an operator selects the Flux setup root
- **THEN** it uses the control plane address and API endpoint from Flux DNS without a worker
- **AND** the VM has two vCPUs and a 2–4 GiB memory range
- **AND** the node trusts the Forgejo registry and accepts Vault OIDC with the Flux administrator group binding
- **AND** the API allowlist uses the node, pod network, deployment, Vault, monitoring and private gateway addresses
- **AND** the module publishes the client credentials and Kubernetes CA at the Flux Vault path

## MODIFIED Requirements

### Requirement: Terraform ingress and certificate controllers

Flux SHALL install Traefik and cert-manager as Terraform-managed Helm releases
using pinned charts and images mirrored in Forgejo.

#### Scenario: Apply the workload root

- **WHEN** an operator applies the workload Terraform root
- **THEN** Terraform installs cert-manager with its CRDs and exposes Traefik HTTPS on the single control plane through a NodePort Service
- **AND** the Service uses local external traffic policy
