# mikrotik-firewall-access Specification

## Purpose

Keep RouterOS administration and DNS provider access with the MikroTik owner.

## Requirements

### Requirement: MikroTik administrator credential ownership

The MikroTik AppRole SHALL use its own administrator credential for
RouterOS provisioning. It SHALL retain its own state and bootstrap
permissions and named DNS credential reads for the dc1 and global views.

#### Scenario: Inspect the administrator grants

- **WHEN** an operator reviews the MikroTik AppRole and DNS policies
- **THEN** the selected DNS views grant reads on their named provider secrets
- **AND** the AppRole does not rely on an ingress administrator credential
