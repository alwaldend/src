# local-inference-vm-retirement Specification

## Purpose

The local inference VM can leave Terraform management without a provider
destroy, a replacement VM or removal of supporting resources.

## Requirements

### Requirement: Retire the Local Inference VM

The provisioning root SHALL omit the Local Inference compute instance and preserve the declarations for its supporting resources.

#### Scenario: An old state still contains the instance

- **WHEN** the provisioning root processes an existing state with the old instance address
- **THEN** Terraform SHALL remove the binding without issuing a provider destroy
- **AND** the configuration SHALL propose no replacement instance
