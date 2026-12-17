## ADDED Requirements

### Requirement: Retire the local website guest

The website SHALL use public routing in DC1 and SHALL no longer provision or
publish images for a local XCP-ng website VM.

#### Scenario: Remove local hosting

- **WHEN** public website routing replaces the local website overrides
- **THEN** the local website VM is removed and both its boot and ACME disks are preserved
- **AND** staging and the previous public origin are left intact
