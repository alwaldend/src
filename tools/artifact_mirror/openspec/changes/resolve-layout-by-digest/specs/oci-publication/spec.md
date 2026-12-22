## ADDED Requirements

### Requirement: Select the pinned manifest

For a supplied OCI layout the mirror SHALL resolve and copy the inventory digest and retain the release tag at the destination.

#### Scenario: Missing pin

- **WHEN** the local layout lacks the pinned manifest
- **THEN** publication fails before registry login
