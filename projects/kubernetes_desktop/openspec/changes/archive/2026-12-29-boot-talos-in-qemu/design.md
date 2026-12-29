## Context

The pinned Talos imager already builds metal disks. The project needs its
own customization point and a way to verify a boot on a host without KVM.

## Goals / Non-Goals

Boot the stock disk under UEFI with VirtIO graphics. Cluster provisioning
and desktop sessions remain separate experiments.

## Decisions

Pass the project disk through Bazel runfiles. Decompress it into a private
temporary directory per invocation so QEMU can write directly to the copy.
Use software emulation and restricted user networking for an isolated boot
with DHCP. Capture the serial console in the boot test.

## Risks / Trade-offs

Emulation is slower than KVM. Keep the hardware-independent boot test
opt-in because it also needs host QEMU and firmware. External time and DNS
requests can fail on the restricted network.
