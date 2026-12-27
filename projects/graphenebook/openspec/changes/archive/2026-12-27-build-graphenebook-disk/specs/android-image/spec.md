## ADDED Requirements

### Requirement: Desktop disk

GrapheneBook SHALL assemble a reproducible raw GPT disk from the desktop
images and EFI System Partition on Linux x86-64.

#### Scenario: Assemble the disk

- **WHEN** a developer builds `:disk`
- **THEN** the disk contains the ESP first, matching A/B boot and verified boot partitions, expanded super and userdata, and blank misc and metadata
- **AND** both GPT copies describe the same 19 partitions
- **AND** the original images remain unchanged

#### Scenario: Invalid desktop inputs

- **WHEN** a required image is missing or sparse expansion fails
- **THEN** the action fails without publishing a disk
