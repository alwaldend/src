## ADDED Requirements

### Requirement: Keep the Flux Operator on the LAN

Shared ingress SHALL exclude the LAN-only Flux Operator from its public routes.

#### Scenario: Render shared Traefik

- **WHEN** the ingress playbook renders Traefik configuration
- **THEN** the rendered public service routes exclude the Flux Operator hostname
