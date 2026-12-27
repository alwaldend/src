## ADDED Requirements

### Requirement: Check shared task routes

Repository checks SHALL detect exchanged trigger assignments for infrastructure, credential handling, source placement and ordinary Bazel execution even if all skill names remain present.

#### Scenario: Exchange two installed routes

- **WHEN** the infrastructure and credential routes select each other's skills
- **THEN** validation identifies the incorrect selections

### Requirement: Keep component credential input private

The Vault credential example SHALL preserve literal input, reject empty or failed reads, and pass the credential only through standard input to the selected command.

#### Scenario: An existing environment variable has the same name

- **WHEN** the operator enters a credential with surrounding whitespace and the input variable was already exported
- **THEN** the command receives the complete input without an extra newline or a copy in its environment
