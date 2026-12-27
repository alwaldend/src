## 1. Package the client

- [x] 1.1 Verify the package against the signed repository index and reproduce the dispatch failure when renamed.
- [x] 1.2 Pin and extract the client and verify its version and bytes through Bazel.

## Verification

The Artifact Registry signature verified, and the amd64 index and Debian
package matched the published SHA-256 digests. The Bazel executable matched
the package's `usr/lib/cuttlefish-common/bin/cvd` byte for byte and reported
version 1.60.2. Invoking it under the generated `cvd_native_binary.exe`
name reproduced the unknown-command error.
