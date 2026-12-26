## 1. Exact checkout policy

- [x] 1.1 Validate and apply file-bound approvals in tracked checkout scans.
- [x] 1.2 Verify unchanged file, changed file, history, and malformed-policy behavior.

## Archive review

checkout.go resolves full file digests only for checkout scans. allowlist.go
rejects invalid coordinates and combined commit and file approvals.
