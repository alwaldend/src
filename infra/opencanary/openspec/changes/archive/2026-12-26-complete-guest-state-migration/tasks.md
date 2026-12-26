## 1. Complete the state transition

- [x] 1.1 Confirm no VM remains at a legacy address.
- [x] 1.2 Remove the temporary mapping and verify the full plan.

## Verification on 2026-12-26

The apply moved the existing VM to `module.opencanary.xenorchestra_vm.this`
with its original ID. The running guest now has a dynamic range of 1–2 GiB.
The full plan showed no changes after removal of the temporary move.
