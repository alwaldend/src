# minimax-h3-reference-to-video Specification

## Purpose

Generate a new video with stereo audio from a text prompt and supplied media references.

## Requirements

### Requirement: Native reference-conditioned generation

The MiniMax H3 Video profile SHALL install the Reference-to-Video workflow,
the Ref2VA checkpoint, and the Turbo LoRA alongside the existing workflows.

#### Scenario: Open the installed workflow

- **WHEN** the operator selects two reference images and describes a video
- **THEN** the workflow uses native Ref2VA conditioning and saves an MP4 with stereo audio

#### Scenario: Switch to Turbo sampling

- **WHEN** the operator enables Turbo
- **THEN** the workflow selects the Turbo LoRA and four sampling steps

### Requirement: Reference-conditioned shot sequence

The H3 catalog SHALL provide a workflow and an App that use the same two ordered picture references on every nonempty prompt line and save the shots with stereo audio in one MP4.

#### Scenario: Direct consecutive shots with shared pictures

- **WHEN** an operator uploads two pictures and enters two shot prompts separated by a blank line
- **THEN** each shot SHALL receive both pictures in the same order, and only the second shot SHALL receive the preceding shot’s final frame as a guide at frame zero
