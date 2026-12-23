# Android launcher

## Purpose

Give users a launchable Android app before they choose or download a local model.

## Requirements

### Requirement: Launch Spellcheck

The Android app SHALL display its name when launched without setup.

#### Scenario: First launch

- **WHEN** a user opens the application without a model
- **THEN** the app shows Spellcheck without requiring a download

### Requirement: Edit a draft

The launcher SHALL allow users to type, paste, clear and copy a draft.

#### Scenario: Copy the draft

- **WHEN** a user taps the copy icon at the top right of a populated draft
- **THEN** the clipboard contains the full draft including line breaks

#### Scenario: Clear the draft

- **WHEN** a user clears the text
- **THEN** the word count resets to zero and paste is available

### Requirement: Size the draft by content

The editor SHALL show four to ten lines, then scroll within the field.

#### Scenario: Focus a short draft

- **WHEN** the keyboard opens with a short draft
- **THEN** the field keeps the same height

#### Scenario: Edit a long draft

- **WHEN** the draft exceeds ten lines
- **THEN** the field stops growing and the entire text remains editable and copyable

#### Scenario: Access clipboard controls

- **WHEN** the draft is empty or populated
- **THEN** the upper-right icon offers paste or copy respectively without covering text

### Requirement: Start typing on launch

The launcher SHALL focus the draft immediately on entry.

#### Scenario: Open with a software keyboard

- **WHEN** the app opens with a software keyboard available and enabled
- **THEN** the keyboard appears and the draft accepts input without a tap

#### Scenario: Dismiss the keyboard

- **WHEN** a user dismisses the keyboard and changes the draft with a clipboard action
- **THEN** the keyboard stays dismissed

### Requirement: Recover a cleared draft

The editor SHALL separate the labeled clear action from the clipboard icon.

#### Scenario: Undo clear

- **WHEN** a user clears the draft and taps Undo
- **THEN** the complete draft returns without changing the clipboard

#### Scenario: Start a new draft

- **WHEN** a user types or pastes after clearing
- **THEN** undo is unavailable for the previous draft

#### Scenario: Review a long draft

- **WHEN** the field scrolls with the keyboard open
- **THEN** the word count and clear action remain above the field below the app bar

### Requirement: Separate editor actions from the app bar

The launcher SHALL reserve the app bar for the app title and app-level actions.

#### Scenario: Type the first word

- **WHEN** a user starts typing
- **THEN** the count and clear button share a row between the app bar and the field without moving the field

### Requirement: Present draft actions as text

The editor SHALL display a borderless text action beside the word count.

#### Scenario: Clear a populated draft

- **WHEN** a user taps Clear
- **THEN** Undo replaces Clear in the same row

### Requirement: Show focus on the filled editor

The editor SHALL use a filled field with four rounded corners and no underline.

#### Scenario: Focus the draft

- **WHEN** the field receives focus
- **THEN** the fill changes and the caret appears without a border or bottom line

### Requirement: Align the word count

The count SHALL align with the start of the draft text.

#### Scenario: Type the first word

- **WHEN** the placeholder gives way to a draft
- **THEN** the count remains aligned with the text inside the field

### Requirement: Identify Spellcheck in the launcher

Spellcheck SHALL provide an adaptive app icon and a text-only app bar.

#### Scenario: Open from the launcher

- **WHEN** a user opens the app
- **THEN** the title aligns with the word count and draft text without a leading icon

### Requirement: Request the keyboard on entry

The editor SHALL explicitly request the software keyboard on initial window focus.

#### Scenario: Dismiss after opening

- **WHEN** the user dismisses the keyboard
- **THEN** updating the draft does not automatically reopen it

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

### Requirement: Separate selection drafts

Open Spellcheck SHALL open a new task for each selection. The app SHALL request
Spellcheck before Open Spellcheck in Android selection results.

#### Scenario: Open a second selection

- **WHEN** the user opens another selection
- **THEN** the source and both drafts remain in separate tasks

#### Scenario: Resolve selection actions

- **WHEN** Android returns the app's selection actions in declared order
- **THEN** Spellcheck precedes Open Spellcheck

### Requirement: Review read-only selections

Spellcheck SHALL open a separate draft without returning a replacement when
the source marks the selection read-only or omits editability.

#### Scenario: Check text from a page

- **WHEN** a caller sends read-only text to Spellcheck
- **THEN** the draft and copyable result show the selection in a new task
- **AND** the caller receives no replacement

### Requirement: Select a model

Settings SHALL offer one selection among No model and the added files.
No model SHALL be the default. All choices SHALL still mirror the draft.

#### Scenario: Remember the choice

- **WHEN** a user selects a model and reopens Settings
- **THEN** the same file is selected and the original draft is preserved

### Requirement: Manage model files

Settings SHALL list model files chosen with the Android document picker across
restarts. Adding a file SHALL leave the current selection unchanged.

#### Scenario: Manage a reference

- **WHEN** a user adds the same document twice
- **THEN** it appears once and removing it leaves the original file intact
- **AND** removing the selected file restores No model
