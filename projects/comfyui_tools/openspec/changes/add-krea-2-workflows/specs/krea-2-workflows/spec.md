## ADDED Requirements

### Requirement: Krea 2 Turbo workflows

The workflow package SHALL provide native Krea 2 Turbo graphs for text-to-image and image style references and an App for text-to-image.

#### Scenario: Import the workflows

- **WHEN** an operator opens the generated workflows in ComfyUI
- **THEN** the text-to-image graph and App SHALL accept a prompt and save an image, and the style-reference graph SHALL also accept a reference image for style conditioning
