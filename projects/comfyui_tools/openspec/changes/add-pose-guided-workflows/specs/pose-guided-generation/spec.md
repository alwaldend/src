## ADDED Requirements

### Requirement: Generate an image from a pose and prompt

The workflow catalog SHALL provide Anima Base v1 and MOSS-Image SFT graphs
and matching Apps that condition generation on a pre-rendered skeleton PNG
and a text prompt.

#### Scenario: Select a rendered pose

- **WHEN** a user opens the pose-guided workflow or its App and chooses a skeleton PNG
- **THEN** the graph routes the image through the matching pose adapter and
  samples from the user's prompt at the selected framing.
