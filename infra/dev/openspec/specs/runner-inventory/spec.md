# runner-inventory Specification

## Purpose

The shared security workflow reads the secure1 runner and dev1 workstation
from the development inventory.

## Requirements

### Requirement: Authoritative secure runner inventory

The development inventory SHALL include `secure1.dev.alwaldend.com` in the
`secure1` group and remain the source consumed by the shared security workflow.

#### Scenario: Resolve the consolidated runner inventory

- **WHEN** the workflow consumes `//infra/dev/ansible:inventory`
- **THEN** it receives the secure1 and dev1 groups from the same authoritative inventory
- **AND** no separate legacy runner inventory is required
