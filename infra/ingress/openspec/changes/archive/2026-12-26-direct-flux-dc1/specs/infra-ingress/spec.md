## MODIFIED Requirements

### Requirement: Route the Flux Operator through public ingress

The public Traefik gateway SHALL require client certificates for public
Operator traffic and verify upstream TLS. DC1 SHALL use direct HTTPS.

#### Scenario: Render shared Traefik

- **WHEN** the public route is rendered
- **THEN** it requires a client certificate and connects over WireGuard to TCP 443 on the MetalLB address from the Flux ingress DNS record
- **AND** it verifies the backend certificate against the Operator name

#### Scenario: Connect through DC1

- **WHEN** the Operator hostname is resolved
- **THEN** the global CNAME points to public ingress and the DC1 CNAME points to the private MetalLB address through the Flux ingress name

#### Scenario: Prepare pod routing

- **WHEN** ingress evaluates the Flux pod route inventory
- **THEN** only the control-plane subnet receives a route and a matching firewall guard
