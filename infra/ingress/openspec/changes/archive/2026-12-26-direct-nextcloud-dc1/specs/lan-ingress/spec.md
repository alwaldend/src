## REMOVED Requirements

### Requirement: Shared LAN ingress endpoint

**Reason**: The shared DC1 proxy is retired.
**Migration**: Switch DNS and let caches drain before removing the gateway.

### Requirement: Nextcloud ingress on the DC1 LAN

**Reason**: The app terminates HTTPS on its dedicated LAN address.
**Migration**: Verify the NAS endpoint directly and through public Traefik.

## ADDED Requirements

### Requirement: Direct NAS backend

Public Traefik SHALL verify Nextcloud HTTPS on the dedicated NAS address
on port 443 using the application hostname. Ansible SHALL take the backend
IP from the app A record at render time.

#### Scenario: Access Nextcloud publicly

- **WHEN** an authenticated client requests Nextcloud through public ingress
- **THEN** the upstream connects over WireGuard without resolving back to ingress
