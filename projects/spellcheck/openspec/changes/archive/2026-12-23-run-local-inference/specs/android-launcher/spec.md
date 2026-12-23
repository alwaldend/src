## MODIFIED Requirements

### Requirement: Mirror the draft

The editor SHALL show a read-only Spellchecked field that mirrors the draft when No model is selected and displays local corrections when a model is selected.

#### Scenario: Copy the result

- **WHEN** No model is selected and a user edits the draft and copies the result
- **THEN** the clipboard contains the updated text including whitespace

### Requirement: Process selected text

The app SHALL offer Spellcheck and Open Spellcheck in the Android text-selection menu.

#### Scenario: Run Spellcheck

- **WHEN** an editor sends an editable selection to Spellcheck
- **THEN** it receives the corrected text on success or the original text when No model is selected
- **AND** failed or canceled checks return no replacement

#### Scenario: Open Spellcheck

- **WHEN** a user chooses Open Spellcheck
- **THEN** the editor opens the selection as a draft and leaves the source unchanged

### Requirement: Select a model

Settings SHALL offer one selection among No model and the added files.
No model SHALL be the default. A selected LiteRT-LM model SHALL run locally.

#### Scenario: Remember the choice

- **WHEN** a user selects a model and reopens Settings
- **THEN** the same file is selected and the original draft is preserved

## ADDED Requirements

### Requirement: Configure the prompt

Settings SHALL allow a saved prompt override shared by both checks and a
reset to the built-in default.

#### Scenario: Restore the default

- **WHEN** a user saves a custom prompt and later resets it
- **THEN** subsequent checks use the app default

### Requirement: Keep corrections current

The editor SHALL discard obsolete responses after edits or settings changes.

#### Scenario: Change the draft

- **WHEN** a draft changes during a check
- **THEN** the old response cannot replace the new result
