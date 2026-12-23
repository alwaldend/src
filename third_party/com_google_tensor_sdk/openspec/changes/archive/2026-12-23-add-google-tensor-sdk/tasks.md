## 1. Host SDK

- [x] 1.1 Pin the SDK package, register it in Bazel and document the separate compiler input.
- [x] 1.2 Verify Python discovery with and without a local payload and reject digest mismatches.
- [x] 1.3 Manage the public wrapper through the shared uv lock and keep the compiler archive separate.
- [x] 1.4 Accept a private HTTPS URL with a required checksum and redact download failures.
- [x] 1.5 Document when to replace host curl and what to verify against the compiler distribution.
