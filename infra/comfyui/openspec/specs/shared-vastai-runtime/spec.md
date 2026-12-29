# shared-vastai-runtime Specification

## Purpose

The image generation rental and offline evaluator share Vast.ai startup logic
while retaining existing ComfyUI model and workflow profiles.

## Requirements

### Requirement: Adopt shared Vast.ai rental and model installation

The ComfyUI component SHALL own its dedicated state and use one worker release for personal and evaluation rentals.

#### Scenario: Use the shared implementation

- **WHEN** a caller uses the shared setup
- **THEN** The component and offline evaluator select the same image and startup contract without shipping application sources in rental requests.
