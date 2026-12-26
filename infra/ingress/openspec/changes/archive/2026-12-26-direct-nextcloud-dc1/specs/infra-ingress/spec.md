## MODIFIED Requirements

### Requirement: Route the Flux Operator through public ingress

The public Traefik gateway SHALL be the sole shared Operator route, with
verified upstream TLS and client certificate authentication.

#### Scenario: Render shared Traefik

- **WHEN** the public route is rendered
- **THEN** it requires a client certificate and verifies the worker certificate against the Operator name

#### Scenario: Connect through DC1

- **WHEN** the Operator hostname is resolved
- **THEN** the ingress name points to the public gateway in both views

## RENAMED Requirements

- FROM: `### Requirement: Route the Flux Operator through both gateways`
- TO: `### Requirement: Route the Flux Operator through public ingress`
