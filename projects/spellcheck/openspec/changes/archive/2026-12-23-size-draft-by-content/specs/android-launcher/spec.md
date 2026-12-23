## ADDED Requirements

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
