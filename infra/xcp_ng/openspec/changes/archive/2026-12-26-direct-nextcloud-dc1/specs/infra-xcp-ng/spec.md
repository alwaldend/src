## REMOVED Requirements

### Requirement: LAN ingress guest provisioning access

**Reason**: Public ingress no longer provisions a LAN gateway.
**Migration**: Retire the guest, then remove its template, network and local
storage from the ingress resource set. Preserve the subject and NAS repository.
