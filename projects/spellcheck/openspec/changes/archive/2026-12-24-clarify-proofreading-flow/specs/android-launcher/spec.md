## MODIFIED Requirements

### Requirement: Explain local proofreading

The README SHALL show how the editor and selection action use local proofreading.

#### Scenario: Read the architecture diagram

- **WHEN** a reader opens the Spellcheck documentation
- **THEN** the diagram shows the input paths, model choice and local inference
- **AND** the figure is available in light and dark themes

#### Scenario: Follow a request to its destination

- **WHEN** a reader follows an editor draft or a selection through the diagram
- **THEN** read-only selections lead to the editor and editable checks return to the caller
- **AND** blank text and missing models bypass inference
- **AND** the figure shows the selected file, private cache and CPU fallback after GPU startup failure
