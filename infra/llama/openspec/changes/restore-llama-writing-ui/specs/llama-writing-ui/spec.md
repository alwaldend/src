## ADDED Requirements

### Requirement: Authenticated llama writing UI

The llama rental SHALL serve the b13019 writing UI through its authenticated HTTPS endpoint.

#### Scenario: Install on the existing Vast rental

- **WHEN** the operator applies the Ansible playbook to the documented b13019 rental
- **THEN** the running llama service serves the verified UI archive at the root URL
- **AND** the same endpoint serves the model API under `/v1`.

#### Scenario: Repeat an installation

- **WHEN** Ansible reapplies the same release to a healthy installation
- **THEN** the llama process continues to run without restarting.
