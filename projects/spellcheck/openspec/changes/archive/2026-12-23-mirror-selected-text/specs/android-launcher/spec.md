## ADDED Requirements

### Requirement: Mirror the draft

The editor SHALL show a read-only Spellchecked field reflecting the current draft.

#### Scenario: Copy the result

- **WHEN** a user edits the draft and copies the result
- **THEN** the clipboard contains the updated text including whitespace

### Requirement: Process selected text

The app SHALL offer Spellcheck and Open Spellcheck in the Android text-selection menu.

#### Scenario: Run Spellcheck

- **WHEN** an editor sends an editable selection to Spellcheck
- **THEN** it receives the unchanged text as the replacement without opening the editor

#### Scenario: Open Spellcheck

- **WHEN** a user chooses Open Spellcheck
- **THEN** the editor shows the selection in both fields and leaves the source unchanged
