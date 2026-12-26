## 1. Implementation

- [x] 1.1 Wire the modules into the Flux root and preserve release bindings.
- [x] 1.2 Verify the plan and apply inputs and compare all four release manifests.

Verified the four address moves and release ordering. A mocked root plan
checks the DC1 address against both module outputs. All four Helm renders
matched the previous release inputs byte for byte. Verified both runtime
packages. A live state migration remains a deployment check.
