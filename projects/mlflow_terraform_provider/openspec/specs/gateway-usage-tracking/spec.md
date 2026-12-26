# gateway-usage-tracking Specification

## Purpose

Terraform can change usage tracking on an existing MLflow gateway endpoint and
read back its current setting.

## Requirements

### Requirement: Terraform manages gateway endpoint usage tracking

The provider SHALL let a gateway endpoint enable or disable usage tracking in place and SHALL refresh the observed setting from MLflow.

#### Scenario: The configured tracking flag changes

- **WHEN** the operator changes the endpoint's usage tracking flag
- **THEN** Terraform updates the flag without replacing the endpoint
- **AND** subsequent refresh reports the applied setting

#### Scenario: The tracking flag is omitted

- **WHEN** the operator creates an endpoint without a usage tracking setting
- **THEN** usage tracking is disabled on creation
- **AND** later unrelated updates preserve the server's current usage tracking setting
