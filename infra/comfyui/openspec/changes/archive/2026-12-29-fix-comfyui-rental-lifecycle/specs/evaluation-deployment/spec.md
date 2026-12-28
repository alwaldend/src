## ADDED Requirements

### Requirement: Independent evaluation credentials

Evaluation commands SHALL use component authentication for each certificate request and SHALL run without a personal web login.

#### Scenario: Empty personal stack

- **WHEN** an evaluation starts after the personal rental has been released
- **THEN** only the team key and component authorization are needed for an ungated model
