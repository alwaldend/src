## 1. Align the Flux Operator image

- [x] 1.1 Resolve the Deployment image and verify its upstream OCI index by digest.
- [x] 1.2 Update the inventory and build its isolated publication target.
- [x] 1.3 Check that a local image override renders the pinned Forgejo reference.

## Verification

The GHCR tag and digest returned identical index bytes for Linux AMD64 and ARM64. The inventory matched the manifest, the publisher built and its inventory test passed. A temporary Kustomize overlay changed only the Deployment image to the Forgejo digest reference.
