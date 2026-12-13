## ADDED Requirements

### Requirement: Staging routing

DNS SHALL route the staging hostname to the dedicated website VM.

#### Scenario: Resolve staging

- **WHEN** a client resolves www-staging.alwaldend.com in either view
- **THEN** the answer selects the current guest address
