# prompt-sequence-exports Specification

## Purpose

Still-image prompt sequences produce a thumbnail, a labeled vertical preview
and a downloadable archive of each run.

## Requirements

### Requirement: Still sequence run exports

A still-image prompt sequence SHALL emit the first generated image as a
standalone thumbnail PNG, an ordered vertical scroll PNG and a ZIP of the run.
The scroll PNG SHALL place the panel number, original filename and the
corresponding sequence prompt above each image. The visible caption SHALL
exclude shared context and the negative prompt.

#### Scenario: An App generates several panels

- **WHEN** a still sequence job completes
- **THEN** App Outputs includes the first generated image, the scroll PNG and a
  downloadable ZIP
- **AND** the ZIP includes original images, expanded prompts and the submitted
  API graph, plus the workflow or App definition when supplied

### Requirement: Distinct reference modes

Sequence Apps SHALL offer distinct text-to-image, shared-source image-to-image,
multi-reference and chained image-to-image workflows.

#### Scenario: Generating without references

- **WHEN** the text-to-image sequence is opened
- **THEN** it generates from noise without requiring any uploaded image

#### Scenario: Generating with multiple references

- **WHEN** the multi-reference sequence is opened
- **THEN** it exposes separate reference image selections that condition every panel

#### Scenario: Reusing a single source

- **WHEN** the shared-source image-to-image sequence is run
- **THEN** every panel starts from the same uploaded image

#### Scenario: Feeding back a generated image

- **WHEN** the chained image-to-image sequence is run
- **THEN** the first panel starts from noise
- **AND** each later panel uses the preceding decoded image as its image-to-image source

#### Scenario: Running the same chained App again

- **WHEN** a user queues another run of the same chained App
- **THEN** the exporter receives the generated images for the new run

#### Scenario: Choosing fractional denoise for later panels

- **WHEN** a user enters a denoise value such as `0.95`
- **THEN** the App submits that value for each panel after the first
