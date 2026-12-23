## ADDED Requirements

### Requirement: Review read-only selections

Spellcheck SHALL open a separate draft without returning a replacement when
the source marks the selection read-only or omits editability.

#### Scenario: Check text from a page

- **WHEN** a caller sends read-only text to Spellcheck
- **THEN** the draft and copyable result show the selection in a new task
- **AND** the caller receives no replacement
