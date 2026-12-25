## ADDED Requirements

### Requirement: External gateway discovery

Flux SHALL allow both shared gateways to reach the private Kubernetes API
and grant each a separate read-only identity scoped to external ingress.

#### Scenario: Discovery stays isolated

- **WHEN** a gateway authenticates with its discovery identity
- **THEN** it may watch Ingresses, Services, EndpointSlices and Secrets in infra-ingress-traefik-discovery
- **AND** the binding grants no writes or access to Flux workload Secrets
