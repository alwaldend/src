## 1. Implementation

- [x] 1.1 Package and validate the accounts root and AL injection without live authentication; document bootstrap permissions and inspect sensitive-field wiring.

- [x] 1.2 Replace RouterOS credential variables with native provider environment injection through the shared helper; verify provider schema validation and inspect credential paths.

## 2. Verification

- [x] 2.1 Validate the exact candidate with repository quality, affected semantic lint and strict OpenSpec checks, recording results and live-operation limits.

- [x] 2.2 Revalidate and locally review the updated candidate, including the provider-environment skill guidance.

## 3. Authorized deployment

- [x] 3.1 Use the MikroTik-owned administrator credential and remove the ingress read policy; verify live account-management permissions and scoped plans.
- [x] 3.2 Apply the reviewed owner changes interactively and verify convergence, preserving existing printer DNS and firewall resources during state transfer.

## Current behavior at archive

The accounts module retains individual printer credentials and a stable
password in Vault. The printer login now belongs to the shared API writers
group.
