## MODIFIED Requirements

### Requirement: Configure the prompt

Settings SHALL allow a saved prompt override shared by both checks and a
reset to the built-in default.
The default SHALL request spelling, grammar and punctuation corrections
without requiring minimal edits.

#### Scenario: Restore the default

- **WHEN** a user saves a custom prompt and later resets it
- **THEN** subsequent checks use the app default
