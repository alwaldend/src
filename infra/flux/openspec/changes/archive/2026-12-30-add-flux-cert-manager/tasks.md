## 1. Install cert-manager and the operator issuer

- [x] 1.1 Cover the reconciliation order, trust, permissions and backend configuration with failing tests.
- [x] 1.2 Add the local platform registrations and issuer, and manage Vault API trust with the cluster.
- [x] 1.3 Document ownership and check the rendered installation and offline Terraform tests.

## Verification

The tests detected a missing registration and an unmanaged Vault backend before implementation. The passing render has 50 installation resources and six issuer resources. Removing the ServiceAccount restriction in a scratch copy failed the permission check. The mocked setup test verifies the endpoint, public CA and absence of a stored reviewer JWT. The public CA validated Vault over HTTPS. Issuer readiness requires post-merge reconciliation.
