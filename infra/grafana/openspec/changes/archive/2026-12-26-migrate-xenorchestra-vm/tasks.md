## 1. Module adoption

- [x] 1.1 Use 2–4 GiB dynamic memory and retain the 20 GiB system disk.
- [x] 1.2 Verify the packaged Terraform configuration offline.
- [x] 1.3 Revalidate against master after the module merges, before publication.

## Verification

Against master 3dd8b95fc, offline validation and the mock migration probe
preserved the guest ID, sizing limits, MACs and disk order. The dynamic floor meets
the 1 GiB static minimum observed on 2026-12-26. No live changes ran.
Keep the moves until the owning state has migrated.
