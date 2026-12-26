# anima-workflows Specification

## Purpose

Let ComfyUI users generate illustrations and prompt sequences with Anima Base v1.

## Requirements

### Requirement: Anima generation workflows

The catalog SHALL provide editable workflows and ComfyUI Apps for Anima text-to-image, image-to-image and prompt-sequence generation.

#### Scenario: Generate an illustration

- **WHEN** the user enters a prompt in the text-to-image App and runs it
- **THEN** the graph samples an image at the selected canvas size and saves it

#### Scenario: Generate from a source image

- **WHEN** the user selects a source image in the image-to-image App
- **THEN** the graph initializes sampling from that image at the selected size and denoise strength

#### Scenario: Generate ordered panels

- **WHEN** the user enters multiple nonempty prompt lines in the prompt-sequence App
- **THEN** each queued job generates one image per line in order with shared negative conditioning and grouped filenames, even if the underlying latent widget contains a larger stored batch size
