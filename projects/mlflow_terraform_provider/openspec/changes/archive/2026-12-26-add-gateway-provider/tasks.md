## 1. Gateway management

- [x] 1.1 Implement and package the provider.
- [x] 1.2 Document and verify gateway provisioning and credential handling.

## Archive review

Gateway provider lifecycle tests cover creation, changes, import and deletion
with MLflow 3.18.0 and Terraform 1.14.8. Write-only key material stays out of
state.
