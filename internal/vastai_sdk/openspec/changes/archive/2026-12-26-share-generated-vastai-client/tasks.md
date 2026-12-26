## 1. Shared client

- [x] 1.0 Expose a single public client package with generated internals; validate the separate prerequisite candidate and provider consumer.

- [x] 1.1 Move generation and API adaptation into this owner, updating imports and dependency visibility.
- [x] 1.2 Register owner discovery and documentation; verify generated compilation and provider CLI fixtures.
- [x] 1.3 Run quality and semantic lint gates and prepare delivery inputs; publication is recorded by AL receipts.
- [x] 1.4 Accept explicit endpoint and API-key fields through a constructor Options value and update the provider consumer.
- [x] 1.5 Preserve escaped URL segments and verify role lifecycle operations through the provider CLI fixture before resolving review feedback.
- [x] 1.6 Reproduce live team-context behavior with Terraform CLI fixtures, handle already-selected team credentials, and use the canonical current-account endpoint without following redirects.
- [x] 1.7 Verify key identity and revocation through generated key-collection reads, including deletion replies without success flags and replies that did not revoke the key.
- [x] 1.8 Preserve ownership when the key collection is unavailable and report the documented team-name conflict without exposing response text.
- [x] 1.9 Distinguish an existing masked environment value from both retrievable content and remote absence.

## Archive review

Tasks 1.4 and 1.5 are done. provider.go uses vastclient.Options. team_test.go
covers an escaped slash through CLI lifecycle and validation.md confirms
passing acceptance.
