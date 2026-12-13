## ADDED Requirements

### Requirement: Optional Codex startup

The repository SHALL omit the Cordis registration while retaining the launcher
for explicit use.

#### Scenario: New session using the repository defaults

- **WHEN** Codex loads the project configuration without overrides
- **THEN** it finds no project registration for Cordis
