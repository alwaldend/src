# ming-image Specification

## Purpose

The Ming-Image 0.2 Design profile pairs ComfyUI workflows and Apps with the 48
GB rental option.

## Requirements

### Requirement: Selectable Ming-Image profile

The image-generation deployment SHALL offer a selectable Ming-Image 0.2 Design
profile for the 48 GB hardware option.

#### Scenario: Install Ming-Image

- **WHEN** an operator selects the Ming-Image profile
- **THEN** the installer stages the pinned public model files and the declared
  ComfyUI workflow and App pairs.
