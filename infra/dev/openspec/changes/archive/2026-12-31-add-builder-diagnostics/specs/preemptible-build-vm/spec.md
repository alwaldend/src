## ADDED Requirements

### Requirement: Development folder diagnostics

The builder SHALL provide a diagnostic YC command with a temporary profile
using the dev folder service account and no Terraform backend.

#### Scenario: Check an unsuccessful rental

- **WHEN** an operator requests the folder ID and lists compute resources
- **THEN** the command uses the existing development credential and leaves the caller's profile unchanged
- **AND** a quota access denial does not trigger a fallback identity
