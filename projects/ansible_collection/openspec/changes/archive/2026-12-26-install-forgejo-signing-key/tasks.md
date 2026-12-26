## 1. Optional signing identity

- [x] 1.1 Add protected pair installation before activation; validate with real Forgejo API signing, repeat and mismatch acceptance cases.
- [x] 1.2 Document inputs and recovery coverage; verify packaging, formatting and semantic lint.

## Archive review

The signing tasks reject mismatches, restrict the private file and derive the
public key for validation. The upgrade fixture verifies signatures and repeat
deployment.
