# moss-image-heal-profile Specification

## Purpose

Install the MOSS-Image-heal model and its workflows through the image-generation profile registry.

## Requirements

### Requirement: Selectable MOSS-Image-heal installation

The image-generation worker SHALL accept `moss-image-heal` as a model profile.

#### Scenario: Install the Heal profile

- **WHEN** an operator selects `moss-image-heal`
- **THEN** the worker installs the pinned Heal checkpoint, MOSS text encoder, small FLUX.2 VAE, Prompt Sequence node and the complete catalog of Heal workflow and App files.
