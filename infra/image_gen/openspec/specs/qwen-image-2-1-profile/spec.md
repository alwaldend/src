# qwen-image-2-1-profile Specification

## Purpose

The Qwen-Image-2.1 profile installs the model, prompt sequence node, workflows
and Apps needed to generate images in ComfyUI.

## Requirements

### Requirement: Selectable Qwen-Image-2.1 profile

The installer SHALL provide a selectable `qwen-image-2-1` profile.

#### Scenario: Install the Qwen-Image-2.1 bundle

- **WHEN** an operator selects `qwen-image-2-1`
- **THEN** the installer stages the pinned model components, the shared prompt
  sequence node, and the declared workflow and App files.
