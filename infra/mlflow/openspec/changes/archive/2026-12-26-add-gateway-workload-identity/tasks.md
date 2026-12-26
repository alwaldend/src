## 1. Gateway workload identity

- [x] 1.1 Declare the Vault role and configure MLflow trust and account reconciliation.
- [x] 1.2 Expose and document the gateway Terraform root and token injector.
- [x] 1.3 Verify the infrastructure configuration and wrapper.
- [x] 1.4 Publish identity metadata through the AppRole stack's existing Vault permissions and verify OIDC account binding.
- [x] 1.5 Stage provider connections and model definitions with callable endpoints deferred until VPN egress is available.
- [x] 1.6 Document the enabled gateway configuration and request paths.

## Archive review

Gateway Terraform receives an audience-specific OIDC token. The inventory
gates endpoints independently and the OIDC verification records account
reconciliation.
