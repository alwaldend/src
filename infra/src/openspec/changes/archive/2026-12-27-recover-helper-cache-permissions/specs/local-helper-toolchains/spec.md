## ADDED Requirements

### Requirement: Recover after a cache repair

Bazel SHALL reuse a helper refreshed by its cache installer after an
unreadable entry caused source fallback.

#### Scenario: An unreadable helper is reinstalled

- **WHEN** a developer runs its cache installer against the same directory
- **THEN** the next invocation can select the refreshed executable
