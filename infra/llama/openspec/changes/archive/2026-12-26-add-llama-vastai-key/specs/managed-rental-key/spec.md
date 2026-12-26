## ADDED Requirements

### Requirement: Managed rental key

The llama rental instructions SHALL identify the managed key issuer as the credential prerequisite.

#### Scenario: Use managed key delivery

- **WHEN** an operator prepares the llama rental
- **THEN** the runbook identifies the Vault policy and the team Terraform root to apply first.
