## ADDED Requirements

### Requirement: Operator certificate issuer

Platform sync SHALL install cert-manager locally and reconcile a Vault Issuer scoped to the Flux Operator after the installation is ready.

#### Scenario: Authenticate without a stored token

- **WHEN** cert-manager authenticates to sign an operator certificate
- **THEN** it can request a token for the designated ServiceAccount in the operator namespace
- **AND** Vault can review the token against the Flux API using the endpoint and public CA managed by cluster setup
- **AND** the issuer uses the existing restricted signing role without a static credential
