## Why

Terraform can manage the MLflow gateway using a bearer token. The repository needs a repeatable way to issue that token and establish the matching MLflow service account.

## What Changes

- Issue an audience-bound Vault identity token under the MLflow AppRole.
- Add a gateway Terraform root with an AL token injector.
- Configure the gateway identity provider on the tracking server and reconcile its external service account through MLflow’s API using the operator’s Vault OIDC login.

## Capabilities

### New Capabilities

- `mlflow-gateway-workload-identity`: Vault-backed authentication for Terraform gateway operations.

### Modified Capabilities

## Impact

The MLflow AppRole stack provisions the signing resources and identity metadata. The tracking deployment reads that metadata independently of the coordinator.
