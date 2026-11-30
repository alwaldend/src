## Purpose

Generate a new video with stereo audio from a text prompt and supplied media references.

## ADDED Requirements

### Requirement: Native reference-conditioned generation

The MiniMax H3 Video profile SHALL install the Reference-to-Video workflow,
the Ref2VA checkpoint, and the Turbo LoRA alongside the existing workflows.

#### Scenario: Open the installed workflow

- **WHEN** the operator selects two reference images and describes a video
- **THEN** the workflow uses native Ref2VA conditioning and saves an MP4 with stereo audio

#### Scenario: Switch to Turbo sampling

- **WHEN** the operator enables Turbo
- **THEN** the workflow selects the Turbo LoRA and four sampling steps
