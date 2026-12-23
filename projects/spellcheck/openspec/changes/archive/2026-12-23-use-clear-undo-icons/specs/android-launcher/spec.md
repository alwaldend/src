## MODIFIED Requirements

### Requirement: Recover a cleared draft

The editor SHALL separate the clear icon from the clipboard icon.

#### Scenario: Undo clear

- **WHEN** a user clears the draft and taps Undo
- **THEN** the complete draft returns without changing the clipboard

#### Scenario: Start a new draft

- **WHEN** a user types or pastes after clearing
- **THEN** undo is unavailable for the previous draft

#### Scenario: Review a long draft

- **WHEN** the field scrolls with the keyboard open
- **THEN** the word count stays at the bottom and Clear stays beside Input

## REMOVED Requirements

### Requirement: Present draft actions as text

**Reason**: The input action now uses icons.
**Migration**: Use the Clear input and Undo clear accessibility labels.

## ADDED Requirements

### Requirement: Present draft actions as icons

The Input row SHALL show an accessible X icon to clear a populated draft.

#### Scenario: Recover from an accidental tap

- **WHEN** a user taps the X icon
- **THEN** an undo arrow in the same position restores the cleared draft in one tap
