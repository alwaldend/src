## 1. Shared OCI layer packaging

- [x] 1.1 Compare the image manifest and publisher inventory before and after the migration.

## Verification

The publication inventory matched the baseline byte for byte. The OCI manifest retained one gzip layer from the macro and the digest `sha256:9f265097cb6327e1d4f3cf23fbe7b8f0681d2f32eca2847ef1f7d317e2ca110e`.
