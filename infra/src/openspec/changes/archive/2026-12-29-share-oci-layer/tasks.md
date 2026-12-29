## 1. Shared OCI layer packaging

- [x] 1.1 Verify the compression modes and archive contents, then compare the three OCI digests.

## Verification

The layer test decoded Zstandard, gzip and plain tar and verified the path, content and mode. Bazel rejected unsupported compression and an explicit extension. All three image inventories matched the baseline.
