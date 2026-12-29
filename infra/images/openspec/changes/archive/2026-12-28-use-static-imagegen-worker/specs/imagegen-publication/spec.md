## ADDED Requirements

### Requirement: Publish the image generation worker

The worker SHALL use the Images registry publishers and one build-derived digest.

#### Scenario: Prepare a release

- **WHEN** the worker inventory is built
- **THEN** both registry tags SHALL reference the same local OCI manifest
