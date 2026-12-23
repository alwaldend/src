## ADDED Requirements

### Requirement: Present draft actions as text

The editor SHALL display a borderless text action beside the word count.

#### Scenario: Clear a populated draft

- **WHEN** a user taps Clear
- **THEN** Undo replaces Clear in the same row

### Requirement: Show focus on the filled editor

The editor SHALL use a filled field with a bottom indicator.

#### Scenario: Focus the draft

- **WHEN** the field receives focus
- **THEN** a line along its bottom edge indicates focus without surrounding the draft
