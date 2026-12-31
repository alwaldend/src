## Context

The locked ARM64 kernel has an EFI stub that accepts device tree and
initramfs paths from the built-in command line.

## Goals / Non-Goals

Produce a file for USB media and report early boot, Binder and NVMe
discovery. Leave installation, Android userspace and updates out of scope.

## Decisions

Use the removable ARM64 EFI fallback path on a single FAT32 system
partition. Load a matching DTB and initramfs from the same volume.
Reuse the existing GPT writer, mtools and kernel archive generator.
Use a static ARM64 init and keep the result visible on the console.

## Risks / Trade-offs

The unsigned development image needs UEFI Secure Boot disabled.
QEMU requires its own device tree. Test the packaged board files directly
and substitute only the DTB in a disposable copy for virtual boot.
Hardware boot requires a test on the laptop.
