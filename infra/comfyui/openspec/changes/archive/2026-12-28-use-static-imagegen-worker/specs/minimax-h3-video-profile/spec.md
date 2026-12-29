## MODIFIED Requirements

### Requirement: Invocation-time profile selection

Terraform SHALL accept profile names from the configuration registry
at invocation time. If either selector is omitted, Terraform SHALL use its
configured default.

#### Scenario: Rent and install a different bundle

- **WHEN** the operator selects a hardware profile and a model profile in Terraform
- **THEN** Terraform plans the rental with the selected GPU, disk, and price limits
- **AND** the worker installs the selected profile's assets and workflows from its corresponding directory
