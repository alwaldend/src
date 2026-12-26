# mlflow-gateway-workload-identity Specification

## Purpose

Terraform administers the MLflow gateway with short-lived Vault identity
tokens and can stage model definitions before exposing endpoints.

## Requirements

### Requirement: Terraform authenticates through a dedicated Vault workload identity

The system SHALL issue a short-lived Vault identity token scoped to the MLflow gateway audience and inject it into the Terraform child process as `MLFLOW_TRACKING_TOKEN`.

#### Scenario: A gateway operator runs Terraform

- **WHEN** an operator runs the gateway Terraform root
- **THEN** the injector supplies a newly issued token for the gateway service account
- **AND** the injector supplies no Vault credential to Terraform

### Requirement: Tracking accepts the gateway account independently of the coordinator

The MLflow deployment SHALL configure non-interactive trust for the gateway issuer and provide an idempotent OIDC-authenticated API command to bind the service account to its declared Vault entity.

#### Scenario: Tracking is deployed without Vast.ai

- **WHEN** the tracking service starts without the coordinator and an administrator reconciles the gateway account
- **THEN** the gateway service account can authenticate using the MLflow AppRole subject and audience
- **AND** the account has the MLflow administrator privilege needed for Terraform administration

### Requirement: The inventory supports staging gateway configuration

The system SHALL manage provider connections and model definitions independently of callable gateway endpoints. The inventory SHALL specify whether Terraform provisions the endpoints.

#### Scenario: Gateway configuration is staged before VPN egress

- **WHEN** the inventory disables endpoint provisioning
- **THEN** Terraform provisions the declared provider connections and model definitions
- **AND** Terraform declares no callable endpoints for those model definitions
