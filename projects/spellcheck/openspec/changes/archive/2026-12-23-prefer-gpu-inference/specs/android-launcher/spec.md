## MODIFIED Requirements

### Requirement: Display editor statistics

Each field SHALL show its own word count at the bottom. Spellchecked SHALL
show the backend used, completed check duration and available generation statistics.
The editor and selection action SHALL try GPU first and fall back to CPU if GPU initialization fails.

#### Scenario: Check an edited draft

- **WHEN** another check is running with animations enabled
- **THEN** a spinner appears beside Spellchecked while the previous result remains visible
- **AND** the new text and statistics replace the old ones together on success

#### Scenario: Check with animations disabled

- **WHEN** a check runs with Android animations disabled
- **THEN** Checking… appears beside Spellchecked while the previous result remains visible
- **AND** the label disappears when the check ends

#### Scenario: GPU initialization succeeds

- **WHEN** a result comes from a GPU engine
- **THEN** its statistics identify GPU

#### Scenario: GPU initialization fails

- **WHEN** the GPU cannot initialize and CPU initialization succeeds
- **THEN** the check runs on CPU and its statistics identify CPU
