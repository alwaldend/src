## ADDED Requirements

### Requirement: Recoverable worker setup

An allocation SHALL use the offer reviewed in its Terraform plan. Editable workflows and poses SHALL become visible only after a complete write and SHALL preserve existing files.

#### Scenario: Marketplace ordering changes

- **WHEN** another matching offer moves ahead of the approved offer during apply
- **THEN** the rental still requests the approved offer

#### Scenario: Interrupted first copy

- **WHEN** the worker fails while writing a new asset
- **THEN** the next start can install the complete asset without overwriting user edits
