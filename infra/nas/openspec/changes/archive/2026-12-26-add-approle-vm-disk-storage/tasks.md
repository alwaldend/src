## 1. Configure AppRole VM disk storage

- [x] 1.1 Declare the per-AppRole NAS namespaces and disk datasets, preserve the existing development namespace owner, and validate both NAS Terraform roots offline.

## Archive review

Dedicated VM disk Terraform consumes encrypted namespaces and exposes the
per-AppRole SMB shares while preserving the dev cache state.
