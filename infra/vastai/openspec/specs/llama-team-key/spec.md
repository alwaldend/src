# llama-team-key Specification

## Purpose

The Vast.ai team manages a dedicated rental key for the llama service and
delivers it to the service's Vault entry.

## Requirements

### Requirement: Llama team key

The team Terraform root SHALL manage and deliver a dedicated llama rental key.

#### Scenario: Use managed key delivery

- **WHEN** the team root is applied
- **THEN** Terraform creates the dedicated key and stores it in the llama AppRole namespace.
