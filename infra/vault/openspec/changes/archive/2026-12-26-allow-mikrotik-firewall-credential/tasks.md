## 1. Scoped access

- [x] 1.1 Add the exact-secret firewall read policy and the global DNS view to the existing MikroTik AppRole; verify the Terraform diff retains existing policies and contains no wildcard or write grant.
- [x] 1.2 Validate the owning Terraform formatting and packaging, strict OpenSpec records, repository quality and semantic lint; record actual outcomes with the paired printer change.

## 2. Operational handoff

- [x] 2.1 Review and apply the targeted owner-module text plan under explicit live authorization; verify a subsequent scoped plan reports no changes.

Publication and exact-candidate review are recorded by the task's local AL receipts.
The paired printer change's
[verification](../../../../../mikrotik/openspec/changes/archive/2026-12-26-allow-wifi-printer-access/verification.md)
records the successful scoped apply, convergence check, and paired printer deployment.

## Current behavior at archive

The paired apply was verified. Commit 7e4ead1aa retired the ingress grant. The
MikroTik root uses its own administrator credential and both DNS views.
