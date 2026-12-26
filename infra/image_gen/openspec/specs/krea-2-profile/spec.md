# krea-2-profile Specification

## Purpose

The Krea 2 Turbo profile installs revision-pinned model weights and native
ComfyUI workflows on the image generation rental.

## Requirements

### Requirement: Krea 2 Turbo installation

The installer SHALL support an opt-in Krea 2 Turbo profile with public revision-pinned weights and native ComfyUI workflows.

#### Scenario: Select the Krea 2 profile

- **WHEN** the Ansible installer is invoked with the `krea-2` model profile
- **THEN** it SHALL install the selected Krea 2 Turbo assets and place the packaged Krea 2 workflows in the ComfyUI workflow library
- **AND** it SHALL install the repository nodes used by the profile's sequence workflows
