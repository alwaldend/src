## 1. Probe

- [x] 1.1 Build the probe and test graph extraction.
- [x] 1.2 Document the on-device acceptance procedure and verification limits.
- [x] 1.3 Replace the standalone launcher with a library for the main app.
- [x] 1.4 Compile the probe directly against LiteRT with Kotlin 2.3.20.
- [x] 1.5 Migrate graph extraction and its regression tests to Kotlin.

## Archive review

TensorProbe requests NPU only, skips CPU fallback and reports failures by
stage. Commit 55468ffc3 scopes UI to PR 347. Device verification remains
separate.
