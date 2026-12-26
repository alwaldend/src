## 1. Module adoption

- [x] 1.1 Preserve component keys and per-guest fixed memory and disk sizes.
- [x] 1.2 Verify the packaged Terraform configuration offline.
- [x] 1.3 Revalidate against master after the module merges, before publication.

## Verification

Against master 3dd8b95fc, offline validation and the mock migration probe
preserved guest IDs, sizing limits, MACs and disk order. No live changes ran.
Keep the moves until the owning state has migrated.
