## 1. Memory floor

- [x] 1.1 Set and document the 1–4 GiB range.
- [x] 1.2 Verify the planned minimum and unchanged maximum with a mock provider.
- [x] 1.3 Apply the migration, verify live bounds and remove the temporary move.

## Verification

The mock migration failed the new minimum assertion with the default range.
It then passed with 1024 MiB minimum, 4096 MiB maximum and the same guest ID.
The owning full plan showed one in-place change and no additions or removals.

## Deployment on 2026-12-26

The apply moved the running guest to `module.victoria_metrics.xenorchestra_vm.this`.
XCP-ng showed unchanged VM and domain IDs and dynamic bounds of 1–4 GiB.
The full plan showed no changes after removal of the temporary move.
Peak demand at the minimum allocation remains untested.
