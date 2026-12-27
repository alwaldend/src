## 1. Launch the desktop

- [x] 1.1 Cover provisioning and launch failures with behavioral tests.
- [x] 1.2 Wire the pinned runtime and implement an isolated development session.
- [x] 1.3 Verify a fresh boot, Settings and shutdown and document usage.

## Verification

The launcher tests cover setup ordering, failure handling and the race
between Cuttlefish assembly and creation of its runtime links. For local
KVM verification a temporary Bazel package supplied the existing desktop
and host outputs in place of the two Soong actions. The normal target
passed Bazel analysis separately.

A fresh guest reported both setup flags as 1 and no lock credential.
Firefox connected over private loopback and displayed Settings and
GrapheneOS Info. Both successful and failed client commands left no
session directory. The README includes a repeatable screenshot command.
