## 1. Namespace ownership

- [x] 1.1 Reproduce duplicate namespace ownership and exercise the bootstrap protections.
- [x] 1.2 Remove the Operator's copy and retain Pod Security warnings and prune protection.
- [x] 1.3 Document the transition and verify the resulting manifests offline.

## Verification

The namespace and Terraform regression tests failed before the change and passed afterwards. The bootstrap renders the same 15 resource IDs. Only the Namespace and FluxInstance manifests differ. Applying the embedded patches to the pinned Operator namespace template and sample controllers omitted only the namespace. Live migration and drift verification require a separate deployment.
