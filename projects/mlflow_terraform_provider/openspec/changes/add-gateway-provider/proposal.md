## Why

Self-hosted MLflow exposes AI Gateway management APIs. Terraform should be able to provision an endpoint and its dependencies from configuration.

## What Changes

- Add a Terraform Plugin Framework provider for MLflow.
- Manage API-key connections, model definitions, and single-model endpoints.

## Capabilities

### New Capabilities

- `gateway-provider`: Terraform management of basic MLflow AI Gateway resources.

### Modified Capabilities

## Impact

Adds a standalone provider binary and repository-local Terraform provider package.
