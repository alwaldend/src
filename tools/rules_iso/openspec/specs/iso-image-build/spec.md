# iso-image-build Specification

## Purpose

The Bazel ISO rule packages declared inputs under chosen root filenames and
assigns the requested volume identifier.

## Requirements

### Requirement: Declared ISO image build

The workspace ISO rule SHALL write an ISO with the declared volume identifier
and place each declared input at its specified root filename.

#### Scenario: Rebuild an image

- **WHEN** the same files, root filenames, and volume identifier are built again
- **THEN** the generated image has identical bytes
