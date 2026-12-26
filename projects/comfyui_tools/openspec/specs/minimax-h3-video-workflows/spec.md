# minimax-h3-video-workflows Specification

## Purpose

Provide local MiniMax H3 Base generation with editable settings and stereo
audio using the model files installed by the rental profile.

## Requirements

### Requirement: Prepared native H3 workflows

The workflow build SHALL generate text-to-video and first/last-frame workflows
with the installed model files preselected and a native MP4 output with audio.

#### Scenario: First and last frames

- **WHEN** the operator selects both keyframes and provides a prompt
- **THEN** the keyframe workflow SHALL condition one video on the prompt and both ordered keyframes

#### Scenario: Prompt only

- **WHEN** the operator queues the text-to-video workflow
- **THEN** the workflow SHALL use the editable prompt without requiring an input image

### Requirement: Chained H3 prompt sequence

The H3 profile SHALL offer an editable workflow and an App with a multiline shot prompt input. One run SHALL produce one MP4 with the clips and their generated audio in prompt order.

#### Scenario: Continue a scene across prompts

- **WHEN** the operator enters two or more nonempty prompt lines with optional blank lines between them
- **THEN** the workflow SHALL generate the first clip from text and condition each subsequent clip on its prompt and the previous clip's final decoded frame

#### Scenario: Single shot

- **WHEN** the operator enters one nonempty line
- **THEN** the same workflow SHALL save one clip with its generated audio
