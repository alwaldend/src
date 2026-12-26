## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Remote deployment identities

Flux SHALL let registered control planes discover its service account signing keys.
It SHALL enable object-level workload identity for Helm and create a dedicated
local deployment identity per registered target without granting it local workload access.

#### Scenario: Register Harbor

- **WHEN** Harbor is registered
- **THEN** the Flux API allows anonymous discovery and key reads alongside health checks
- **AND** the issuer record contains only the endpoint, source address and public Kubernetes CA
- **AND** the Flux cluster skips trust in itself
- **AND** the Harbor account in its own namespace has token automount disabled
