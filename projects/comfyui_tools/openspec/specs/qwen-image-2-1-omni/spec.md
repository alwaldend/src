# qwen-image-2-1-omni Specification

## Purpose

Expose the ChatR Labs Omni model for image generation and reference editing through the existing ComfyUI installation.

## Requirements

### Requirement: Selectable Qwen-Image 2.1 Omni profile

The image-generation catalog SHALL provide a `qwen-image-2-1-omni` profile with the pinned ChatR Labs FP8 checkpoint, the Qwen-Image 2.1 text encoder and VAE, and editable workflows and Apps for text-to-image, single-image editing, two-reference editing, and prompt sequences.

#### Scenario: Install the Omni profile

- **WHEN** an operator selects `qwen-image-2-1-omni`
- **THEN** the installer resolves the matching model files and Omni workflows.

#### Scenario: Open an Omni workflow

- **WHEN** a user opens an Omni workflow or App
- **THEN** the workflow selects the Omni checkpoint and starts with 35 steps, CFG 5, and the ER-SDE sampler with simple scheduling.
