# openposes-collection Specification

## Purpose

Provide a reproducible collection of pose references that ComfyUI users can
reuse across compatible image generation workflows.

## Requirements

### Requirement: Retrieve paired OpenPose references

The repository SHALL verify the digest of the original OpenPoses v2.0
archive and expose its extracted pose files through the collection target.

#### Scenario: Select a pose for reuse

- **WHEN** a user builds the collection target and lists its output files
- **THEN** the outputs contain 46 skeleton PNGs and 46 matching OpenPose JSON
  files with their upstream filenames.
