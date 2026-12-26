# approle-transit-signing Specification

## Purpose

The AppRole module can restrict release signing to one Vault Transit key and
the hash algorithms selected by the caller.

## Requirements

### Requirement: Scope release-signing roles to their own keys

The Vault AppRole module SHALL support an opt-in signing policy for a single
Transit key. The policy SHALL allow only the configured hash endpoints,
provide read-only access to the public certificate in place of general
access to the role's KV subtree.

#### Scenario: Evaluate a release role

- **WHEN** a release role enables the signing policy
- **THEN** it can sign with its named key and read its public certificate
- **AND** it cannot read other entries in its private KV subtree through the signing policy
