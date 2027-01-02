## 1. Bootstrap discovery

- [x] 1.1 Reproduce the missing anonymous grant in the offline Terraform test.
- [x] 1.2 Include the built-in discovery binding in the bootstrap and Bazel inputs.
- [x] 1.3 Document ownership and verify the rendered permissions and resource inventory.

## Verification

The offline bootstrap test failed on the missing grant and rejected a copy with the broader `view` role. All four bootstrap and Terraform checks passed with the discovery role. Comparing the Kustomize builds showed one new binding and no changes to the other 15 resources.

Before deployment, anonymous requests for both documents returned 403. The installed role allowed only GET on those URLs and their trailing-slash variants. Live verification requires a bootstrap apply.
