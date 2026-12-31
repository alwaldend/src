## ADDED Requirements

### Requirement: Manual lock selection

The Repo lock macro SHALL support manual selection for the complete
set of lock targets.

#### Scenario: Explicit lock maintenance

- **WHEN** a caller supplies the manual tag
- **THEN** wildcard builds and tests skip the lock, updater and freshness checks
- **AND** developers can still select those targets by name
