## ADDED Requirements

### Requirement: LAN ingress guest provisioning access

Xen Orchestra infrastructure SHALL declare Fedora guest provisioning inputs
for the existing ingress deployment identity.

#### Scenario: Reconcile the LAN ingress resource set

- **WHEN** the LAN ingress identity and storage are available
- **THEN** its resource set includes the DC1 Fedora template, network and
  storage used by the ingress guest
