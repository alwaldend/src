## ADDED Requirements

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
