## ADDED Requirements

### Requirement: Prebuilt Zenbook desktop image

GrapheneBook SHALL provide the pinned portable Zenbook desktop USB image
without requiring either GrapheneOS source checkout.

#### Scenario: Retrieve the prebuilt disk

- **WHEN** a developer builds the prebuilt target by name
- **THEN** the resulting disk matches the pinned SHA-256 digest
- **AND** the source-built image retains its own output path

#### Scenario: Select routine targets

- **WHEN** a developer builds, tests or fetches targets using `//...`
- **THEN** GrapheneBook does not request the prebuilt image
