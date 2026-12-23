## MODIFIED Requirements

### Requirement: Explain local proofreading

The README SHALL show both paths through the on-device check in one compact diagram.

#### Scenario: Read the architecture diagram

- **WHEN** a reader opens the overview
- **THEN** both entry points share a single on-device check in light and dark themes

#### Scenario: Follow a request to its destination

- **WHEN** a reader opens the diagram in either theme
- **THEN** the editor draft leads to the displayed result and the editable selection leads to replacement
- **AND** the surrounding text explains read-only selections, skipped inference, model caching and CPU fallback
