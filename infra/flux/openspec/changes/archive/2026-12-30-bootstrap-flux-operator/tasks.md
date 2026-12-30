## 1. Bootstrap the operator

- [x] 1.1 Connect the workload backend, Kubernetes CA and ephemeral Vault login to the Terraform root.
- [x] 1.2 Stage the overlay and install its prerequisites and operator in order.
- [x] 1.3 Document the scope and verify the backend-free root, real render and resource boundaries.

## Verification

The offline Terraform test rendered all 13 objects and checked the namespace,
CRDs and operator workload with Kubernetes operations overridden. The packaged
plan and apply commands both include the local manifest tree, workload backend,
cluster CA reference and matching OIDC audience. The provider accepted a test
kubeconfig with a dummy token. No live plan or apply ran.
