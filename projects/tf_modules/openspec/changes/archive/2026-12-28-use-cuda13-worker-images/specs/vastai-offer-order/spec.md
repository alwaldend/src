## ADDED Requirements

### Requirement: Select CUDA 13 hosts by default

The default Vast.ai offer query SHALL require a reported CUDA capability of at least 13.0 while retaining the existing hardware, pricing and verification constraints.

#### Scenario: Select a default host

- **WHEN** a consumer requests a GPU with the shared defaults
- **THEN** the submitted search SHALL require cuda_max_good of at least 13.0
