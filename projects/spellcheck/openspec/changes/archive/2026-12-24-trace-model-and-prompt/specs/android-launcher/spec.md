## MODIFIED Requirements

### Requirement: Explain local proofreading

The README SHALL show the Android components and their data flows in one diagram.

#### Scenario: Read the architecture diagram

- **WHEN** a reader opens the overview
- **THEN** both entry points share a single on-device check in light and dark themes
- **AND** the app boundary contains the editor, selection action, preferences, inference worker, private cache and LiteRT-LM engine
- **AND** the selected model file and calling app are outside that boundary

#### Scenario: Follow a request to its destination

- **WHEN** a reader opens the diagram in either theme
- **THEN** the editor draft leads to the displayed result and the editable selection leads to replacement
- **AND** the surrounding text explains read-only selections, skipped inference, model caching and CPU fallback

#### Scenario: Trace model selection and inference

- **WHEN** a reader follows the Settings connections
- **THEN** the diagram shows the user choosing a model through Android’s file picker or overriding the prompt
- **AND** the worker sends the prompt and text to LiteRT-LM and receives the reply and statistics on a separate arrow
