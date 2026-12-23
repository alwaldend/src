## ADDED Requirements

### Requirement: Start typing on launch

The launcher SHALL focus the draft immediately on entry.

#### Scenario: Open with a software keyboard

- **WHEN** the app opens with a software keyboard available and enabled
- **THEN** the keyboard appears and the draft accepts input without a tap

#### Scenario: Dismiss the keyboard

- **WHEN** a user dismisses the keyboard and changes the draft with a clipboard action
- **THEN** the keyboard stays dismissed
