## MODIFIED Requirements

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
- **THEN** the upper-right icon offers paste or copy respectively without covering text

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
- **THEN** the word count stays at the bottom and Clear stays beside Input

### Requirement: Separate editor actions from the app bar

The launcher SHALL reserve the app bar for the app title and app-level actions.

#### Scenario: Type the first word

- **WHEN** a user starts typing
- **THEN** Clear appears beside Input without moving either box

### Requirement: Present draft actions as text

The editor SHALL display a borderless text action beside Input.

#### Scenario: Clear a populated draft

- **WHEN** a user taps Clear
- **THEN** Undo replaces Clear in the same row

## ADDED Requirements

### Requirement: Display editor statistics

Each field SHALL show its own word count at the bottom. Spellchecked SHALL
show the completed check duration and available generation statistics.

#### Scenario: Check an edited draft

- **WHEN** another check is running
- **THEN** a spinner appears beside Spellchecked while the previous result remains visible
- **AND** the new text and statistics replace the old ones together on success
