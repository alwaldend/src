## 1. Collection migration

- [x] 1.1 Reproduce the missing README and mismatched versions with a packaged Galaxy test.
- [x] 1.2 Adopt the shared rules, fix Galaxy metadata and verify both public targets with the test.
- [x] 1.3 Check a packaged role consumer and document the build and verification commands.

## Verification

The packaging test first reported four stale direct pins and a missing README.
The corrected test discovered `alwaldend.main` and all six locked collections
in Bazel runfiles. Its `collections.json` records their versions. The existing
Forgejo runner registration test passed with zero live operations.

The lock contents are unchanged. This check covers declared direct versions
and discovery of every locked artifact. It does not claim that every optional
role dependency is present. The K3s bootstrap role references `kubernetes.core`
and the hardening manifest lists `community.mysql`. Both are absent from this
lock and would need separate dependency review before inclusion.
