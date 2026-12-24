## ADDED Requirements

### Requirement: Custom worker startup

The infrastructure skill SHALL prefer image-provided SSH and Entrypoint mode for custom Vast.ai workers.

#### Scenario: Entrypoint rental

- **WHEN** an operator needs a shell without package downloads
- **THEN** recommend direct port mapping and verified host keys
