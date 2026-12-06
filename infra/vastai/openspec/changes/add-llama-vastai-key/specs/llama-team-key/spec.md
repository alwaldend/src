## ADDED Requirements

### Requirement: Llama team key

The team Terraform root SHALL manage and deliver a dedicated llama rental key.

#### Scenario: Use managed key delivery

- **WHEN** the team root is applied
- **THEN** Terraform creates the dedicated key and stores it in the llama AppRole namespace.
