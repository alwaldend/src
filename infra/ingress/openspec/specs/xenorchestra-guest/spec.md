# xenorchestra-guest Specification

## Purpose

Keep the public gateway independent of a local Xen Orchestra guest.

## Requirements

### Requirement: Retire the local guest

Ingress SHALL provision no local VM or corresponding access rules.

#### Scenario: Evaluate ingress setup

- **WHEN** the ingress root is planned
- **THEN** only public ingress remains provisioned and permitted to reach the Flux pod web port
