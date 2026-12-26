## 1. Module adoption

- [x] 1.1 Keep 4 GiB fixed and retain the three ordered disks.
- [x] 1.2 Verify the packaged Terraform configuration offline.
- [x] 1.3 Revalidate against master after the module merges, before publication.

## Verification

Against master 3dd8b95fc, offline validation and the mock migration probe
preserved the guest ID, sizing limits, MACs and disk order. No live changes ran.
Keep the moves until the owning state has migrated.
