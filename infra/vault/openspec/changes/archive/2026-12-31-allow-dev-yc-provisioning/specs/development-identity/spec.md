## ADDED Requirements

### Requirement: Scoped development provisioning credential

The development AppRole SHALL be able to read the IAM key for its Yandex
folder without receiving general access to that folder's Vault records.

#### Scenario: Authenticate development provisioning

- **WHEN** the dev Yandex root authenticates through the AppRole
- **THEN** its grant allows reading only the src-infra-dev account IAM key in the Yandex subtree
- **AND** the grant excludes writes, listing and access to static storage keys
