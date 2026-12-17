## ADDED Requirements

### Requirement: Verify existing package writers

Forgejo SHALL resolve each package writer against its Vault login identity before granting access.

#### Scenario: Grant package access to a service account

- **WHEN** an existing package writer is targeted
- **THEN** the grant requires the configured OIDC source and matching Vault entity
- **AND** unrelated user provisioning is excluded
