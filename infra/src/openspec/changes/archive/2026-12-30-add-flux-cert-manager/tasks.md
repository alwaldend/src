## 1. Package upstream cert-manager

- [x] 1.1 Verify the manifest and license, add Bazel pins and vendor both files.
- [x] 1.2 Check freshness, repeat the update and render the base offline.

## Verification

The manifest matched the v1.20.3 publisher asset digest and the license matched the release tag. Repeating both generators produced identical outputs. The freshness tests passed and the base rendered 49 objects offline.
