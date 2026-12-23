## ADDED Requirements

### Requirement: Edit a draft

The launcher SHALL allow users to type, paste, clear and copy a draft.

#### Scenario: Copy the draft

- **WHEN** a user taps the copy icon at the top right of a populated draft
- **THEN** the clipboard contains the full draft including line breaks

#### Scenario: Clear the draft

- **WHEN** a user clears the text
- **THEN** the word count resets to zero and paste is available
