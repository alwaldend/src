## ADDED Requirements

### Requirement: Flux Operator overlay

The [Flux Operator overlay](../../../flux-operator/kustomization.yaml) SHALL render the local upstream base with the operator image pinned to its Forgejo mirror digest.

#### Scenario: Render the bootstrap operator

- **WHEN** a maintainer builds the overlay offline
- **THEN** it includes the upstream CRDs and operator Deployment in the expected scope
- **AND** the Deployment uses the digest from the operator image inventory
- **AND** it creates no FluxInstance or Secret
