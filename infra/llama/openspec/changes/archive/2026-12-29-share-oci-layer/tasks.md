## 1. Shared OCI layer packaging

- [x] 1.1 Compare the image manifest and publisher inventory before and after the migration.

## Verification

The publication inventory matched the baseline byte for byte. The OCI manifest retained four gzip layers from the macro and the digest `sha256:ae378580fb4d5ce234af13c4a3a9bd01d2536d5e69e802806126b9d6362b7774`.
