## ADDED Requirements

### Requirement: Default to a larger single-session context

Terraform SHALL default new rentals to one slot with 262144 tokens.
The Ansible runtime configuration SHALL default to one slot with 262144
tokens and verify the active context. It SHALL preserve the existing rental.

#### Scenario: Apply the default context to a running rental

- **WHEN** the operator applies Ansible without a context override
- **THEN** llama.cpp serves one slot with a 262144-token context on the same rental

#### Scenario: Model fails to serve the requested context

- **WHEN** the server fails to resume with the requested context after a configuration change
- **THEN** Ansible restores the previous startup arguments, restarts the service, and reports the deployment failure
