## ADDED Requirements

### Requirement: Select an exact GPU model

The llama Terraform root SHALL accept an optional exact Vast.ai GPU model
while enforcing the existing offer requirements.

#### Scenario: An operator selects a GPU model

- **WHEN** an operator supplies a GPU model for rental creation
- **THEN** the offer search is restricted to that model
