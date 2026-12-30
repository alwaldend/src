## 1. Add and verify the skill

- [x] 1.1 Cover discovery, Bazel vendoring, first-party layout and Secret ownership.
- [x] 1.2 Package the canonical skill and align the repository routes.
- [x] 1.3 Verify a local overlay with a vendored base and ExternalSecret and check the skill bundle.
- [x] 1.4 Require local paths throughout the build and cover pinned transitive resources in the evaluation cases.

## Verification

The original route chose repo-infra. The new route and discovery checks passed after registration, and the shared evaluation configuration loaded offline. A local fixture rendered the documented ExternalSecret with the expected Secret name and key, a digest override and a namespace patch. The hub output contained only its connection and remote reconciler. No secrets or live systems were accessed.
