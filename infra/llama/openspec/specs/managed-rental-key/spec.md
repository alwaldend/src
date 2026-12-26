# managed-rental-key Specification

## Purpose

The llama rental uses a dedicated Vast.ai key from the managed issuer as a
prerequisite for provisioning.

## Requirements

### Requirement: Managed rental key

The llama rental instructions SHALL identify the managed key issuer as the credential prerequisite.

#### Scenario: Use managed key delivery

- **WHEN** an operator prepares the llama rental
- **THEN** the runbook identifies the Vault policy and the team Terraform root to apply first.
