## 1. Expose the local base to Bazel

- [x] 1.1 Stage the two Kustomize inputs for the consumer.
- [x] 1.2 Verify upstream freshness and the offline render.

## Verification

Both generated freshness tests and the consuming inventory test passed. The file group contains only the vendored Kustomization and install manifest. The test copies runfiles into a temporary tree to keep the default load restrictions enabled.
