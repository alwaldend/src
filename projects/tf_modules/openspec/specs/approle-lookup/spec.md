# approle-lookup Specification

## Purpose

Vault AppRole tokens can receive group and entity lookup permissions
independently without granting them to group members.

## Requirements

### Requirement: Independent lookup permissions

The module SHALL attach each enabled lookup policy to the role token only.
Both options SHALL default to false and preserve caller-supplied policies.

#### Scenario: No opt-in

- **WHEN** neither option is set
- **THEN** the module adds no identity lookup policies

#### Scenario: Select a lookup

- **WHEN** a caller enables group lookup, entity lookup or both
- **THEN** the token receives the selected policies and the member group remains unchanged
