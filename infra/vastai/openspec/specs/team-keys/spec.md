# team-keys Specification

## Purpose

Direct membership in the Vast.ai rental group determines which infrastructure
AppRoles receive dedicated team keys.

## Requirements

### Requirement: Group-owned rental eligibility

The Vast.ai AppRole root SHALL own the issuer and rental group. The team
root SHALL issue a dedicated key to each direct infrastructure AppRole member.

#### Scenario: Preserve current consumers

- **WHEN** image generation and llama are members
- **THEN** their existing key names and exact Vault destinations remain unchanged

#### Scenario: Change membership

- **WHEN** a different eligible member replaces a consumer
- **THEN** only current members receive component deliveries and the internal rental key is preserved

#### Scenario: Reject ambiguous delivery

- **WHEN** a member is outside the infrastructure namespace or collides with an internal key
- **THEN** planning fails before issuing credentials
