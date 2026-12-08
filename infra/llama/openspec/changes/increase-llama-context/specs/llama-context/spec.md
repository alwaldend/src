## ADDED Requirements

### Requirement: Default to a larger single-session context

The rental configuration SHALL default to one slot with 262144 tokens.

#### Scenario: Rent with default context settings

- **WHEN** an operator provisions a rental without overriding the context size
- **THEN** the server starts with one slot and a 262144-token context
