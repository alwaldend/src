## REMOVED Requirements

### Requirement: Guest memory range

**Reason**: The dedicated LAN guest is no longer needed.
**Migration**: Retire the guest through its owning setup root after DNS cutover.

## ADDED Requirements

### Requirement: Retire the local guest

Ingress SHALL provision no local VM or corresponding access rules.

#### Scenario: Evaluate ingress setup

- **WHEN** the ingress root is planned
- **THEN** only public ingress remains provisioned and permitted to reach the Flux pod web port
