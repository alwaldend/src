# shared-vastai-runtime Specification

## Purpose

The image generation rental and offline evaluator share Vast.ai startup logic
while retaining existing ComfyUI model and workflow profiles.

## Requirements

### Requirement: Adopt shared Vast.ai rental and model installation

Image generation SHALL continue to use its existing Terraform state addresses, runtime configuration, and Ansible entry points.

#### Scenario: Use the shared implementation

- **WHEN** a caller uses the shared setup
- **THEN** The component and offline evaluator resolve the shared startup template and existing model and workflow profiles continue through the ComfyUI adapters.
