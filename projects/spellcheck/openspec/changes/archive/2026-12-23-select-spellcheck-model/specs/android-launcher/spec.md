## ADDED Requirements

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
