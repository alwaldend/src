# xenorchestra-vm-guidance Specification

## Purpose

Direct Terraform authors to the shared XCP-ng VM implementation.

## Requirements

### Requirement: Shared VM module

The infrastructure skill SHALL require projects/tf_modules/xenorchestra_vm
for Terraform-managed XCP-ng VMs and explain safe memory sizing and migration.

#### Scenario: Adopt a guest with unknown balloon support

- **WHEN** an author moves an existing guest without confirmed balloon support
- **THEN** the skill requires the module, address preservation and fixed RAM until verified
