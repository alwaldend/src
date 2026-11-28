## ADDED Requirements

### Requirement: Provide a dedicated load-balanced HTTP proxy on yc1

The yc1 node SHALL provide an authenticated HTTP proxy over TLS on a dedicated port. It SHALL use the existing Mullvad balancer and its health selection and blocked fallback.

#### Scenario: Route an eligible HTTP proxy connection

- **WHEN** an eligible connection authenticates to the dedicated yc1 HTTP proxy
- **THEN** Xray routes the connection through the same Mullvad balancer used by the VLESS load-balancing inbound

#### Scenario: Route a connection to a relay-specific HTTP proxy

- **WHEN** an eligible connection authenticates to an existing relay-specific HTTP proxy
- **THEN** Xray routes the connection through the corresponding WireGuard outbound
