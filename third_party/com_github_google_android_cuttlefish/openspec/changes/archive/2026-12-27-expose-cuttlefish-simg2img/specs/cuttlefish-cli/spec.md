## ADDED Requirements

### Requirement: Android sparse image converter

Bazel SHALL expose simg2img from the pinned Cuttlefish archive.

#### Scenario: Expand an Android partition

- **WHEN** GrapheneBook requests the converter on Linux x86-64
- **THEN** it can expand Android sparse images without installing a package
