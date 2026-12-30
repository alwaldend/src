## ADDED Requirements

### Requirement: Private Traefik ingress

Flux SHALL reconcile Traefik on its own cluster after the MetalLB ingress pool is available.

#### Scenario: Claim the reserved listener

- **WHEN** the local Traefik Kustomization reconciles
- **THEN** its Service explicitly requests the pool containing the ingress address reserved by DNS
- **AND** discovery permissions cover only the Traefik and Flux namespaces for namespaced resources
- **AND** installing the controller alone creates no application route
