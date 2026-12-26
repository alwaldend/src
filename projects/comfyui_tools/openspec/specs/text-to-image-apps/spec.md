# text-to-image-apps Specification

## Purpose

Provide ComfyUI Apps for the catalog's standard and Base text-to-image graphs.

## Requirements

### Requirement: Native text-to-image Apps

The workflow catalog SHALL produce a native ComfyUI App companion for each
`txt2img` and `txt2img-base` graph, preserving the graph's model and generation
defaults. Specialized sampling variants can remain editable graphs.

#### Scenario: Import a text-to-image App

- **WHEN** a user imports a generated `.app.json` companion into ComfyUI
- **THEN** it opens in App mode with editable prompt, canvas dimensions, seed
  and a saved-image gallery
- **AND** it exposes steps and guidance when the profile allows those controls
- **AND** it exposes a negative prompt when the graph accepts negative text

#### Scenario: Change canvas dimensions in the FLUX.2 dev App

- **WHEN** a user changes the width or height
- **THEN** the selected value controls both the starting latent and the scheduler
