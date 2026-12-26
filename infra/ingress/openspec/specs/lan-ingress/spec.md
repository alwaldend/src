# lan-ingress Specification

## Purpose

Define how the public gateway reaches Nextcloud on the DC1 LAN.

## Requirements

### Requirement: Direct NAS backend

Public Traefik SHALL verify Nextcloud HTTPS on the dedicated NAS address
on port 443 using the application hostname. Ansible SHALL take the backend
IP from the app A record at render time.

#### Scenario: Access Nextcloud publicly

- **WHEN** an authenticated client requests Nextcloud through public ingress
- **THEN** the upstream connects over WireGuard without resolving back to ingress
