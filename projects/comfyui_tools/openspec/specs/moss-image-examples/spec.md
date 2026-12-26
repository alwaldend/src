# moss-image-examples Specification

## Purpose

Supply editable native MOSS-Image examples for text generation, layout guidance
and image adapters using the matching deployment profile's local models.

## Requirements

### Requirement: Six native example workflows

The workflow catalog SHALL generate SFT/Base text-to-image and layout-guided
examples, one edit example and one color/depth example using native nodes and
filenames selected from the model configuration.

#### Scenario: Load generation examples

- **WHEN** a user loads an SFT or Base text-to-image or layout example
- **THEN** the graph exposes editable prompt and sampling controls and saves an image

#### Scenario: Supply an edit reference

- **WHEN** a user selects a reference image and edit instruction
- **THEN** the edit graph uses the edit LoRA and MOSS edit conditioning on both branches

#### Scenario: Supply prepared control maps

- **WHEN** a user selects a region map and depth map at the output size
- **THEN** the control graph uses the control adapter without installing a depth estimator

### Requirement: Prompt sequence variants

Each of the six native examples SHALL have a sequence variant that generates one
image per nonempty prompt line, shares one negative prompt and its original
reference/layout/control inputs, displays panel progress and saves uniquely
grouped ordered filenames.

#### Scenario: Queue several panel prompts

- **WHEN** a user queues a sequence example with several nonempty prompt lines
- **THEN** one native job saves the corresponding ordered panels using the same
  shared inputs and run-specific filename group

### Requirement: Euler Base sampling variant

The workflow catalog SHALL include a separate Base text-to-image workflow with
50 Euler steps, CFG 3, and the simple scheduler.

#### Scenario: Open the Euler Base variant

- **WHEN** a user opens `txt2img-base-euler-50-moss-image.json`
- **THEN** the graph loads the Base checkpoint with the Euler variant's defaults

### Requirement: Two-reference image editing

The catalog SHALL include a separate edit workflow that uses Image 1 as the
base and Image 2 as the donor.

#### Scenario: Load a base and donor image

- **WHEN** the user selects both images in the two-reference workflow
- **THEN** both images enter the positive and negative edit encoders in that
  order and the scaled base determines the output dimensions
