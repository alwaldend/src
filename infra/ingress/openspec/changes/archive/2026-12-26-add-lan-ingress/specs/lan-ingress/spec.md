## Purpose

Provide a dedicated reverse proxy endpoint for services on the DC1 LAN.

## ADDED Requirements

### Requirement: Shared LAN ingress endpoint

Infrastructure declarations SHALL provision a DC1 guest with private DNS and
serve a Vault-issued HTTPS endpoint with host-based routing.

#### Scenario: Check ingress health from DC1

- **WHEN** a DC1 client with the Vault CA requests the ingress hostname and
  health path after deployment
- **THEN** HTTP redirects to HTTPS and HTTPS returns a successful health response

#### Scenario: Inspect the ingress exposure

- **WHEN** the LAN ingress configuration is deployed
- **THEN** the ingress name is published in DC1 DNS only and web traffic is
  allowed from the declared DC1 LAN networks

#### Scenario: Deploy both ingress groups

- **WHEN** the playbook runs without a host limit
- **THEN** it runs the LAN ingress play before the public ingress play

### Requirement: Nextcloud ingress on the DC1 LAN

DC1 ingress SHALL route `cloud.alwaldend.com` to the same verified HTTPS
upstream as public ingress and accept clients without a client certificate.

#### Scenario: Connect to Nextcloud through DC1 ingress

- **WHEN** a DC1 client requests `cloud.alwaldend.com` without a client certificate
- **THEN** DC1 ingress serves a Vault-issued server certificate and proxies to the NAS app
