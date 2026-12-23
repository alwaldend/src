## MODIFIED Requirements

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
