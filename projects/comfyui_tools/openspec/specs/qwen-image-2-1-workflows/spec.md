# qwen-image-2-1-workflows Specification

## Purpose

Qwen-Image-2.1 graphs and Apps support prompt sequences and image editing with
one or two references.

## Requirements

### Requirement: Qwen-Image-2.1 workflows and Apps

The catalog SHALL provide an editable graph and an App for text-to-image,
single-image editing, two-reference editing, and prompt sequences.

#### Scenario: Generate an image from text

- **WHEN** a user supplies a scene prompt and dimensions
- **THEN** the workflow samples the requested canvas and saves the decoded image.

#### Scenario: Edit from references

- **WHEN** a user supplies the required images and an edit instruction
- **THEN** the workflow conditions on those references and derives the canvas
  dimensions from the first reference.

#### Scenario: Generate a prompt sequence

- **WHEN** the user supplies multiple prompts
- **THEN** the workflow independently generates one image per prompt and exports the sequence.
