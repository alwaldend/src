# vastai-provider-identity Specification

## Purpose

Isolate the Vast.ai Terraform provider project's validation credentials and state.

## Requirements

### Requirement: Isolated project identity

The provider project SHALL use its own AppRole and standard namespace
policy for its validation credential and test backend. It SHALL receive
no general infrastructure membership, Yandex Cloud policy or cross-role
grant for the personal bootstrap credential.

#### Scenario: Read the validation credential

- **WHEN** the provider project runs its configured validation workflow
- **THEN** it selects the credential and backend under its own AppRole namespace
- **AND** its grants do not permit reads from unrelated namespaces
