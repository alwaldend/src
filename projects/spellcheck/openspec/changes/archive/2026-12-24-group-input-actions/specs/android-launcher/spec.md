## MODIFIED Requirements

### Requirement: Recover a cleared draft

The editor SHALL place clear or undo directly beside the clipboard button.

#### Scenario: Undo clear

- **WHEN** a user clears the draft and taps Undo
- **THEN** the complete draft returns without changing the clipboard

#### Scenario: Start a new draft

- **WHEN** a user types or pastes after clearing
- **THEN** undo is unavailable for the previous draft

#### Scenario: Review a long draft

- **WHEN** the field scrolls with the keyboard open
- **THEN** the word count stays at the bottom and Clear stays beside Input
