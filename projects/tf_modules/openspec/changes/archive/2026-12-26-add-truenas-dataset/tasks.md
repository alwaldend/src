## 1. Reusable dataset module

- [x] 1.1 Implement parent/config inputs, direct-child validation, filesystem/permission/share defaults, inherited encryption and protected lifecycle; verify with pinned-provider validation.
- [x] 1.2 Wire NAS shared-parent/namespaces and runner cache calls directly in HCL; verify packaged sources and preserve imported NAS addresses.
- [x] 1.3 Document caller ownership and record non-deploying validation.

## Archive review

truenas_dataset/main.tf guards deletion and inherits encryption, limits
traversal inheritance and grants scoped SMB access.
