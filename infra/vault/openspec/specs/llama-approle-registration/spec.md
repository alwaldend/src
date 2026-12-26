# llama-approle-registration Specification

## Purpose

The shared Vault configuration recognizes the llama AppRole managed by its own
provisioning project.

## Requirements

### Requirement: Llama approle registration

Shared Vault configuration SHALL recognize the independently provisioned llama AppRole.

#### Scenario: Use the component configuration

- **WHEN** the standalone llama AppRole is provisioned and shared Vault membership is reconciled
- **THEN** the shared approles group includes the llama AppRole entity and the AppRole root can use the existing administrative state backend.
