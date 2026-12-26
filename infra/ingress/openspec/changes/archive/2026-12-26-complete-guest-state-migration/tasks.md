## 1. Complete the state transition

- [x] 1.1 Set the existing boot size explicitly and verify the VM-only plan.
- [x] 1.2 Apply only the guest migration and confirm identity, memory and disk size.
- [x] 1.3 Remove the temporary mapping and verify the full plan.

## Verification on 2026-12-26

The partial apply moved the running guest to
`module.xcp_ng.module.host1.xenorchestra_vm.this` and set 1–2 GiB dynamic RAM.
XCP-ng reported the same VM and domain IDs and the same 5122 MiB boot disk.
The old address was absent. The full plan after cleanup had no VM changes.
Nine RouterOS additions and three WireGuard and KMS updates remain deferred.
