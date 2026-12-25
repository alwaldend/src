## ADDED Requirements

### Requirement: Operator ingress identities

The Operator ingress chart SHALL derive names from the Helm release and
qualify cluster-scoped roles and bindings with the release namespace.

#### Scenario: Install the Operator ingress

- **WHEN** the Flux workload root renders its ingress release
- **THEN** the Operator references the rendered CA ConfigMap and Issuer
- **AND** Vault accepts the issuer audience and service account selected by the release
