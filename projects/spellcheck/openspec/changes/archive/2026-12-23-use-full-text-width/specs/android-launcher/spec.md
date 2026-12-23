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
- **THEN** the Input title row offers paste or copy respectively at its right edge
- **AND** the Spellchecked title row offers copy when populated
- **AND** neither text area reserves a column for icons
