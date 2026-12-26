## ADDED Requirements

### Requirement: Select reusable evaluation configuration and cases

Promptfoo evaluation and offline validation targets SHALL accept a named
profile from a shared configuration and a separate case file.

#### Scenario: Two targets use the same profile with different case files

- **WHEN** both targets select the same shared profile and different case files
- **THEN** each invocation loads the common settings and its own cases
