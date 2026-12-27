## 1. Clarify shared workflows

- [x] 1.1 Update Bazel and OpenSpec selection examples and check their offline evaluation configurations.
- [x] 1.2 Regenerate discovery and verify the resulting AL copies against their sources.

## Verification

- The four updated AL skills built and their offline evaluation configurations passed. The cases distinguish running an existing target from editing the graph, and planning from implementation or resumption.
- Two runs of the discovery updater produced identical AL instructions. The generated copies matched their sources and the discovery and routing tests passed.
