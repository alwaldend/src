# personal-kv-ui-access Specification

## Purpose

Vault lets the account owner browse personal secrets from the mount root while
keeping other users' secret values private.

## Requirements

### Requirement: Personal KV browser access

The human operator of the personal AppRole SHALL receive its existing
namespace policy through the role's member group. The policy SHALL support
navigation through the KV metadata ancestors without granting read access
to other namespaces' secret values or anonymous mount access.

#### Scenario: Browse from the secrets mount

- **WHEN** the authenticated operator navigates from the mount root into the personal namespace
- **THEN** each parent listing is permitted with and without a trailing slash
- **AND** the operator can access records in that namespace
- **AND** the navigation grants do not permit reading other namespaces' values
