## 1. Move repository assets

- [x] 1.1 Verify project access and migrate the tracked payloads.
- [x] 1.2 Verify retrieval, remove LFS tracking and update CI and guidance.
- [x] 1.3 Replace checkout links and the CI scan with lazy Bazel downloads. Verify the original digests and a temporary local override.

## Current behavior at archive

tools/rclone/extensions.bzl derives immutable asset keys from paths and
integrity values, and verifies on-demand downloads without a mount or LFS.
