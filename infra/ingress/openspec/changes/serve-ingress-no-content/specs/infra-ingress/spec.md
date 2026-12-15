## ADDED Requirements

### Requirement: Authenticated ingress probe

Public ingress SHALL request a certificate for the exact ingress domain and
require a verified client certificate on every path.

#### Scenario: Probe an arbitrary path

- **WHEN** an authenticated client requests any path on the ingress hostname
- **THEN** Traefik returns HTTP 418 with no body without contacting an upstream

#### Scenario: Omit the client certificate

- **WHEN** a client connects without a client certificate
- **THEN** Traefik rejects the connection before returning an HTTP response
