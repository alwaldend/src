# lan-ingress Specification

## Purpose

Provide a dedicated reverse proxy endpoint for services on the DC1 LAN.

## Requirements

### Requirement: Shared LAN ingress endpoint

Infrastructure declarations SHALL provision a DC1 guest with private DNS and
serve a Vault-issued HTTPS endpoint with host-based routing.

#### Scenario: Check ingress health from DC1

- **WHEN** a DC1 client with the Vault CA requests
  `host1.dc1.ingress.alwaldend.com/ping` after deployment
- **THEN** HTTP redirects to HTTPS and HTTPS returns a successful health response

#### Scenario: Inspect the ingress exposure

- **WHEN** the LAN ingress configuration is deployed
- **THEN** the guest name `host1.dc1.ingress.alwaldend.com` is published only in DC1
- **AND** the shared ingress name resolves to the local gateway in DC1 and the public gateway elsewhere
- **AND** the LAN guest allows web traffic from the declared DC1 networks

#### Scenario: Deploy both ingress groups

- **WHEN** the playbook runs without a host limit
- **THEN** it runs the LAN ingress play before the public ingress play

### Requirement: Nextcloud ingress on the DC1 LAN

DC1 ingress SHALL route `cloud.alwaldend.com` to the same verified HTTPS
upstream as public ingress and accept clients without a client certificate.

#### Scenario: Connect to Nextcloud through DC1 ingress

- **WHEN** a DC1 client requests `cloud.alwaldend.com` without a client certificate
- **THEN** DC1 ingress serves a Vault-issued server certificate and proxies to the NAS app
