## ADDED Requirements

### Requirement: Bundled FAT tools

Bazel SHALL provide the mtools executable from the pinned Cuttlefish package.

#### Scenario: Build a FAT image

- **WHEN** GrapheneBook requests the FAT utility on Linux x86-64
- **THEN** it can invoke the bundled executable as `mtools` without installation
