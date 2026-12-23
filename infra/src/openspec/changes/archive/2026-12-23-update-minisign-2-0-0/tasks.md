## 1. Dependency update

- [x] 1.1 Verify the latest stable publisher release and its signature, and
      update the existing binary lock without changing its platform contract.
- [x] 1.2 Reconcile generated module data and verify the pinned binary reports
      version 2.0.0 through the toolchain alias.

## 2. Validation

- [x] 2.1 Validate the lock, build the narrowest consumer, and run the
      repository buildifier test before delivery. Git and delivery receipts
      own publication state.

The downloaded archive verified against the official-release key
`RWQf6LRCGA9i53mlYecO4IzT51TGPpvWucNSCh1CBM0QTaLn73Y7GFO3` with the pinned
0.12 binary. The lock validates through `binary_toolchain`, the module
regeneration and lockfile reconciliation produced no diff beyond the package
lock, the rebuilt alias reports `minisign 2.0.0`, `//tools/bzlenv:bzlenv`
builds, and `//:buildifier_test` passes.
