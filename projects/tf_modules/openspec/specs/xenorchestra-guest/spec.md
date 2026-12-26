# xenorchestra-guest Specification

## Purpose

Preserve guest lifecycle safeguards when adopting the shared Xen Orchestra module.

## Requirements

### Requirement: Static VM lifecycle policies

The module SHALL support creation-only cloud configuration, creation-only
template and cloud configuration together, and VM destruction protection.

#### Scenario: Adopt a running guest

- **WHEN** the existing VM moves to the shared module
- **THEN** the selected lifecycle rule stays in force at the new address
