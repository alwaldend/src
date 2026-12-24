## ADDED Requirements

### Requirement: Route the Flux Operator through both gateways

Shared ingress SHALL direct the ingress name to the local gateway in DC1 and the public gateway globally.

#### Scenario: Render shared Traefik

- **WHEN** the ingress playbook renders Traefik configuration
- **THEN** public ingress requires a verified client certificate and verifies the worker certificate against the Operator hostname

#### Scenario: Connect through DC1

- **WHEN** a LAN client connects on 443 to the Operator hostname
- **THEN** DC1 Traefik serves a Vault-issued certificate and verifies the worker certificate against the Operator hostname
