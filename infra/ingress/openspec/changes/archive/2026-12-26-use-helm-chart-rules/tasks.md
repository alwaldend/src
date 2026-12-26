## 1. Discovery chart

- [x] 1.1 Migrate packaging and verify the archive and release permissions.

## Evidence

The discovery archive matched `7e6460bd1` byte for byte. Helm lint and
the discovery test passed. Two release names each produced the same
ServiceAccount, Role and RoleBinding as before.
