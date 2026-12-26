# gateway-provider Specification

## Purpose

Terraform manages MLflow gateway connections, models and endpoints without
storing connection API keys in state.

## Requirements

### Requirement: Terraform can provision a single-model gateway endpoint

The provider SHALL manage an MLflow API-key connection, model definition, and single-primary-model endpoint using the tracking server management API.

#### Scenario: Terraform provisions and removes a gateway

- **WHEN** Terraform applies a connection, model definition, and named endpoint linked by resource IDs
- **THEN** MLflow stores those resources and exposes the endpoint under the configured name
- **AND** Terraform can refresh, update, and remove the resources

### Requirement: Connection API keys are write-only

Terraform SHALL send the connection API key during creation and explicit rotation without persisting the value in state.

#### Scenario: The operator rotates an API key

- **WHEN** the operator supplies a new API key and changes its revision
- **THEN** the provider updates the existing MLflow connection
- **AND** the API key remains absent from Terraform state
