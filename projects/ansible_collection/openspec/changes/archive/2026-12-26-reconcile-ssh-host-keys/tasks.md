## 1. Reconciliation

- [x] 1.1 Create missing key pairs in the shared SSH role before discovery and remove secure1's special case; verify empty and partial isolated key directories without rotating existing keys.
- [x] 1.2 Verify repeat convergence and packaged development playbook syntax, then run owner-local OpenSpec, repository quality and semantic lint checks.

## Archive review

SSH creates RSA, ECDSA and Ed25519 host keys with regeneration disabled and
caller-selected RSA size before discovery and signing.
