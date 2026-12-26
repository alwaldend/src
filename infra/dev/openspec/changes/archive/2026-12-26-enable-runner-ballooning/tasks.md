## 1. Enable runner ballooning

- [x] 1.1 Test the VM memory bounds with a mock provider.
- [x] 1.2 Configure and document dynamic memory for secure1.
- [x] 1.3 Review the live plan and apply only the requested change.
- [x] 1.4 Verify live bounds, VM identity, the runner service and a clean plan.

## Verification

A backend-free Terraform mock plan against the runner module call failed
with the fixed allocation and passed with 4294967296 and 17179869184
bytes as the provider's minimum and maximum. The offline checks passed.

On 2026-12-26 at 09:54 UTC the full apply changed only the VM minimum in
place. The following full plan showed no changes. XCP-ng confirmed 4–16 GiB
with unchanged VM and domain IDs. The runner service remained active and
the guest reported no new out-of-memory kills. Actual RAM remained near
16 GiB. Heavy builds at the minimum allocation were not tested.
