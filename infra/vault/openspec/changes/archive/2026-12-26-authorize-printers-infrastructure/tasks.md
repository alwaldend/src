## 1. Implementation

- [x] 1.1 Add the printers AppRole and exact-secret read policy; verify policy paths, AppRole membership and Terraform formatting.

## 2. Verification

- [x] 2.1 Validate the exact candidate with repository quality, affected semantic lint and strict OpenSpec checks, recording results and live-operation limits.

## 3. Authorized deployment

- [x] 3.1 Use the MikroTik-owned administrator credential and remove the ingress read policy; verify live account-management permissions and scoped plans.
- [x] 3.2 Apply the reviewed owner changes interactively and verify convergence, preserving existing printer DNS and firewall resources during state transfer.

## Current behavior at archive

Printers now uses global DNS and a direct API writer group membership with a
per-AppRole MikroTik login. The old administrator read was removed.
