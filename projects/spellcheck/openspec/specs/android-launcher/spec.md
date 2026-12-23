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

Input and Spellchecked SHALL split the available editor height equally and scroll independently.

#### Scenario: Focus a short draft

- **WHEN** the keyboard opens with a short draft
- **THEN** both boxes fit above it when their minimum controls fit

#### Scenario: Edit a long draft

- **WHEN** either text exceeds its box
- **THEN** the text scrolls inside its box while the footer stays visible

#### Scenario: Access clipboard controls

- **WHEN** the draft is empty or populated
- **THEN** the Input title row offers paste or copy respectively at its right edge
- **AND** the Spellchecked title row offers copy when populated
- **AND** neither text area reserves a column for icons

### Requirement: Start typing on launch

The launcher SHALL focus the draft immediately on entry.

#### Scenario: Open with a software keyboard

- **WHEN** the app opens with a software keyboard available and enabled
- **THEN** the keyboard appears and the draft accepts input without a tap

#### Scenario: Dismiss the keyboard

- **WHEN** a user dismisses the keyboard and changes the draft with a clipboard action
- **THEN** the keyboard stays dismissed

#### Scenario: Resume editing below a short draft

- **WHEN** the user hides the keyboard and taps unused space below the draft
- **THEN** the keyboard reopens with the same insertion point or selection
- **AND** tapping directly on text still moves the cursor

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

### Requirement: Separate editor actions from the app bar

The launcher SHALL reserve the app bar for the app title and app-level actions.

#### Scenario: Type the first word

- **WHEN** a user starts typing
- **THEN** Clear appears beside Input without moving either box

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
No model SHALL be the default. A selected LiteRT-LM model SHALL run locally.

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

### Requirement: Configure the prompt

Settings SHALL allow a saved prompt override shared by both checks and a
reset to the built-in default.
The default SHALL request spelling, grammar and punctuation corrections
without requiring minimal edits.

#### Scenario: Restore the default

- **WHEN** a user saves a custom prompt and later resets it
- **THEN** subsequent checks use the app default

### Requirement: Keep corrections current

The editor SHALL discard obsolete responses after edits or settings changes.

#### Scenario: Change the draft

- **WHEN** a draft changes during a check
- **THEN** the old response cannot replace the new result

### Requirement: Display editor statistics

Each field SHALL show its own word count at the bottom. Spellchecked SHALL
show the backend used, completed check duration and available generation statistics.
The editor and selection action SHALL try GPU first and fall back to CPU if GPU initialization fails.

#### Scenario: Check an edited draft

- **WHEN** another check is running with animations enabled
- **THEN** a spinner appears beside Spellchecked while the previous result remains visible
- **AND** the new text and statistics replace the old ones together on success

#### Scenario: Check with animations disabled

- **WHEN** a check runs with Android animations disabled
- **THEN** Checking… appears beside Spellchecked while the previous result remains visible
- **AND** the label disappears when the check ends

#### Scenario: GPU initialization succeeds

- **WHEN** a result comes from a GPU engine
- **THEN** its statistics identify GPU

#### Scenario: GPU initialization fails

- **WHEN** the GPU cannot initialize and CPU initialization succeeds
- **THEN** the check runs on CPU and its statistics identify CPU

### Requirement: Present draft actions as icons

The Input row SHALL show an accessible X icon to clear a populated draft.

#### Scenario: Recover from an accidental tap

- **WHEN** a user taps the X icon
- **THEN** an undo arrow in the same position restores the cleared draft in one tap

### Requirement: Explain local proofreading

The README SHALL show the Android components and their data flows in one diagram.

#### Scenario: Read the architecture diagram

- **WHEN** a reader opens the overview
- **THEN** both entry points share a single on-device check in light and dark themes
- **AND** the app boundary contains the editor, selection action, preferences, inference worker, private cache and LiteRT-LM engine
- **AND** the selected model file and calling app are outside that boundary

#### Scenario: Follow a request to its destination

- **WHEN** a reader opens the diagram in either theme
- **THEN** the editor draft leads to the displayed result and the editable selection leads to replacement
- **AND** the surrounding text explains read-only selections, skipped inference, model caching and CPU fallback

#### Scenario: Trace model selection and inference

- **WHEN** a reader follows the Settings connections
- **THEN** the diagram shows the user choosing a model through Android’s file picker or overriding the prompt
- **AND** the worker sends the prompt and text to LiteRT-LM and receives the reply and statistics on a separate arrow
