## Context

The current Android product expects Cuttlefish boot settings, virtual
graphics and host service replies. The PC must expose standard devices.

## Goals / Non-Goals

Exercise UEFI boot and image attachment on a generic x86-64 PC. A native
Android product and an installer are separate work.

## Decisions

Use the paired EDK II code and variable template from the locked QEMU
firmware descriptor. Reuse the dev tool, display selection and serial
console. Default to the UEFI shell with a 64 GiB empty NVMe device backed
by a zero source with a temporary write overlay. Booting the EFI partition
alone fails because the Android loader expects a populated Android disk.
Use read-only USB and temporary overlays for local disks and NVRAM.

## Risks / Trade-offs

The EFI application can require platform services that stock OVMF lacks.
Report what actually executes. The VM intentionally forgets installations
on exit and provides no external network access.
