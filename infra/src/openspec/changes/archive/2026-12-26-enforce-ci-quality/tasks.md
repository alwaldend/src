## 1. Enforce repository CI quality checks

- [x] 1.1 Validate Gazelle drift and the semantic lint phase in CI.
- [x] 1.2 Confirm the direct archive imports resolve without a module warning.
- [x] 1.3 Reconcile generated BUILD files across the repository and expand the
      Gazelle CI test to the root workspace.

## Archive review

Root CI runs Gazelle drift tests and semantic lint, and the Forgejo summary
includes the lint outcome.
