## 1. Configure and verify

- [x] 1.1 Cover discovery, issuer publication and rendered account isolation with offline tests.
- [x] 1.2 Publish the public issuer details separately from administrator access. Allow registered nodes to discover signing keys. Enable object identity for helm-controller and create a local account with no workload permissions.
- [x] 1.3 Document deployment prerequisites and verify the resulting configuration.

## Verification

Rendered the FluxInstance release with Harbor, two targets and no targets.
The chart test confirmed the dedicated account, helm-controller feature
gate and discovery-only binding. The setup test verified the Harbor node
allowlist and the exact public KV payload with mocked infrastructure.
No live change or end-to-end authentication test was performed.
