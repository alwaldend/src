# moss-reference-storyboards Specification

## Purpose

Generate related illustrations from distinct visual references and per-panel instructions.

## Requirements

### Requirement: Ordered storyboard inputs

The MOSS storyboard App SHALL offer a selectable edit checkpoint, four separately encoded images, shared instructions and one action per panel.

#### Scenario: A new scene with an approved reference

- **WHEN** a user supplies four references and two prompts
- **THEN** each edit uses all four images in order on both conditioning branches and exports the panel results in sequence

### Requirement: Skeleton-guided illustration

The pose workflow SHALL use a separate SFT skeleton pass and a selectable edit checkpoint.

#### Scenario: Transfer an appearance to a new pose

- **WHEN** the user supplies a skeleton, scene prompt and three appearance or continuity references
- **THEN** the rendered pose occupies the first edit input followed by the three uploaded references
