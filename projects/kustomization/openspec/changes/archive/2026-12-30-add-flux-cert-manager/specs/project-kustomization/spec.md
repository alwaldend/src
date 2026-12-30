## ADDED Requirements

### Requirement: Vendored cert-manager installation

The reusable cert-manager Kustomization SHALL render the upstream installation offline with all runtime images pinned to Forgejo digests.

#### Scenario: Render the controller and webhook

- **WHEN** a cluster consumes the reusable base
- **THEN** the certificate APIs, admission webhooks and three controller workloads are present
- **AND** the HTTP-01 solver uses the mirrored image even though the controller selects it through an argument
- **AND** the base leaves issuers and certificates to the cluster
