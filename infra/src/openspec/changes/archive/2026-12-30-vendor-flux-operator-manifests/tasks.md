## 1. Vendor and validate Flux Operator

- [x] 1.1 Pin and materialize the release YAML and license with Bazel.
- [x] 1.2 Add the local base and document the update and freshness targets.
- [x] 1.3 Verify stale output detection, repeatable updates and an offline render.

## Verification

The release checksum and source license matched both Bazel downloads. The generated tests caught missing and modified files and passed after the updater restored the pinned bytes. Repeating the update kept both checksums unchanged. The local base rendered 13 matching objects, including four CRDs and the upstream cluster-admin binding. It created no Secret or FluxInstance.
