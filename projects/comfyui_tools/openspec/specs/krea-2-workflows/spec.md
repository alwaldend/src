# krea-2-workflows Specification

## Purpose

Krea 2 Turbo graphs and ComfyUI Apps support single images, style references
and prompt sequences.

## Requirements

### Requirement: Krea 2 Turbo workflows

The workflow package SHALL provide matching Krea 2 Turbo graphs and Apps for single images and prompt sequences.

#### Scenario: Import the workflows

- **WHEN** an operator opens the generated workflows in ComfyUI
- **THEN** the text-to-image graph and App SHALL accept a prompt and save an image, and the style-reference graph SHALL also accept a reference image for style conditioning

#### Scenario: Vary a source or reuse a style

- **WHEN** an operator selects image-to-image or a style-reference workflow
- **THEN** image-to-image SHALL initialize sampling from the resized source, and the style workflows SHALL condition a fresh canvas on one or two uploaded style images

#### Scenario: Generate a sequence

- **WHEN** an operator supplies panel prompts and shared context
- **THEN** the selected workflow SHALL generate panels from fresh noise, a fixed source, two blended sources, or the preceding panel, or generate from noise with one or two shared style references
- **AND** the graph and its App SHALL use the sequence exporter
