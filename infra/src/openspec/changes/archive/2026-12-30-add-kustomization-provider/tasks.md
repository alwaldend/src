## 1. Add the Kustomization provider

- [x] 1.1 Verify the publisher's Linux AMD64 archive and pin the provider in the shared mirror.
- [x] 1.2 Document the provider label, check the rendered output and run offline mirror tests.

## Verification

The registry, publisher checksums and Bazel ZIP agreed on the SHA-256 digest. The new test failed without the provider. The pinned provider rendered the prefixed ConfigMap after the launcher staged the local files, and the existing isolation test passed.

A separate offline Terraform test rendered all 13 resources in the Flux Operator overlay. The first priority group contained the namespace and four CRDs, the second contained eight resources, and the Deployment retained its Forgejo digest. No live cluster was contacted.
