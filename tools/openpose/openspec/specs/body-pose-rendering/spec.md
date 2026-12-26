# body-pose-rendering Specification

## Purpose

Convert edited OpenPose body keypoints into reproducible skeleton images
for pose-conditioned image generation.

## Requirements

### Requirement: Render a frame of body keypoints

The command SHALL render each person's visible COCO-18 body joints and
limbs on a black canvas at the dimensions in the input frame.

#### Scenario: Render an edited collection pose

- **WHEN** a caller supplies a collection-format frame to
  `bazel run //tools/openpose -- render --input <json> --output <png>`
- **THEN** the command writes a PNG with the colored skeletons positioned
  according to the supplied coordinates.

#### Scenario: Invalid frame

- **WHEN** the input has invalid canvas dimensions or malformed joint triples
- **THEN** the command reports the error and exits unsuccessfully.

### Requirement: Author and render a pose with the repository skill

The repository SHALL provide a discoverable `repo-openpose` skill that
describes how to author or edit a body pose and render it with the CLI.

#### Scenario: Render a variation

- **WHEN** an agent follows the skill to edit a reference pose
- **THEN** it can locate the source keypoints, edit them and render a PNG
  for use with a compatible pose adapter.
