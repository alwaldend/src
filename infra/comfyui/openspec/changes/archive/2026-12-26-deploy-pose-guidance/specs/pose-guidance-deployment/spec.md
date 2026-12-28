## ADDED Requirements

### Requirement: Install the pose-guided profile assets

The application installation SHALL stage the paired OpenPoses reference
files and the model-specific dependencies required by the selected pose
workflow.

#### Scenario: Install a profile with pose guidance

- **WHEN** the operator installs the Anima or MOSS-Image SFT profile
- **THEN** the installed workflow and its App can select all 46 skeleton
  images named `input/openposes_<stem>.png`, including the default pose
- **AND** each image has matching editable keypoints at
  `input/openposes/<stem>.json`.
