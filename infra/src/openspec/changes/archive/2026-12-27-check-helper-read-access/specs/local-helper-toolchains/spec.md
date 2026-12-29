## MODIFIED Requirements

### Requirement: Recover after a cache repair

Bazel SHALL reuse a helper refreshed by its cache installer after an
unreadable entry caused source fallback. Readability SHALL reflect the
developer's access even when another account owns the file.

#### Scenario: An unreadable helper is reinstalled

- **WHEN** a developer runs its cache installer against the same directory
- **THEN** the next invocation can select the refreshed executable

#### Scenario: A different account owns the original executable

- **WHEN** only the owner can read a helper and the developer replaces it
- **THEN** the cache signals the repair even if the filename stays the same
