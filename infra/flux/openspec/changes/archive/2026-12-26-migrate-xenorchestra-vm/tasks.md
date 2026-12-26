## 1. Module adoption

- [x] 1.1 Keep both Talos guests at 4 GiB fixed. Preserve the seed lifecycle and only rebootstrap on control-plane replacement.
- [x] 1.2 Verify the packaged Terraform configuration offline.
- [x] 1.3 Revalidate against master after the module merges, before publication.

## Verification

Against master 3dd8b95fc, offline validation and the mock migration probe
preserved guest IDs, sizing limits, MACs and disk order. Mock replacements rebuilt the cluster only for a new control plane. No live changes ran.
Keep the moves until the owning state has migrated.
