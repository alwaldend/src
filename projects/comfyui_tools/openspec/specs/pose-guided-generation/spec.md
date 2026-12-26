# pose-guided-generation Specification

## Purpose

Anima and MOSS-Image workflows use a skeleton image and prompt to guide a
pose, with an optional character reference.

## Requirements

### Requirement: Generate an image from a pose and prompt

The workflow catalog SHALL provide Anima Base v1 and MOSS-Image SFT graphs
and matching Apps that condition generation on a pre-rendered skeleton PNG
and a text prompt.

#### Scenario: Select a rendered pose

- **WHEN** a user opens the pose-guided workflow or its App and chooses a skeleton PNG
- **THEN** the graph routes the image through the matching pose adapter and
  samples from the user's prompt at the selected framing.

### Requirement: Combine a pose with a character image

Each profile SHALL provide an editable workflow and matching App with separate
inputs for the skeleton and the character reference.

#### Scenario: Change the pose of a referenced character

- **WHEN** a user selects a skeleton, uploads a character image, enters a prompt and runs the App
- **THEN** the workflow uses both images in their respective roles and saves the final image.
