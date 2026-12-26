# anima-profile Specification

## Purpose

Make Anima Base v1 available for installation on the managed image-generation rental.

## Requirements

### Requirement: Selectable Anima profile

The installer SHALL accept `anima` as a model profile and stage its locally runnable assets.

#### Scenario: Install Anima

- **WHEN** the operator selects the Anima profile for application installation
- **THEN** the installer stages the checkpoint, encoder and VAE in their ComfyUI model directories, installs the Prompt Sequence node, and saves each Anima workflow and App
- **AND** the public downloads can be installed without a Hugging Face token
