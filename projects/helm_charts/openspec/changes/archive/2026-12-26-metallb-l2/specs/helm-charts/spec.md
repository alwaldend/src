## REMOVED Requirements

### Requirement: Traefik HTTPS host port

**Reason**: The ingress service receives a dedicated LAN address through MetalLB.
**Migration**: Install the upstream Traefik chart with a LoadBalancer Service and request an address from the new pool.

## ADDED Requirements

### Requirement: MetalLB layer 2 address pool

The shared chart SHALL create one opt-in IPAddressPool for named workload
namespaces and an L2Advertisement selecting only that pool.

#### Scenario: Configure a dedicated pool

- **WHEN** an installer supplies reserved addresses and eligible namespaces
- **THEN** the pool and advertisement share the release namespace and full name
- **AND** the pool disables automatic assignment and limits allocation to those namespaces
- **AND** the advertisement references only that pool

#### Scenario: Reject incomplete pool configuration

- **WHEN** an address or namespace list is missing, empty or contains blank entries
- **THEN** the chart fails to render
