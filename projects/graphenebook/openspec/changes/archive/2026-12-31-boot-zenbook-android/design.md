## Context

The pinned Cuttlefish desktop uses x86-64. The Zenbook runs the ARM64
kernel and can load a ramdisk directly from EFI.

## Goals / Non-Goals

Run Android init, native services and the MiniDroid boot sequence on the
existing kernel. Keep the graphical desktop and installation separate.

## Decisions

Use the pinned ARM64 MiniDroid product for its small native environment.
Load the payloads through EFI and keep writable state in RAM. Reuse the
diagnostic USB layout and the virtual device tree substitution test.

## Risks / Trade-offs

The images need additional RAM. The Cuttlefish virtual hardware and its
partition layout differ from a laptop. Verify the Android boot marker
in QEMU and describe what remains to be checked on the physical machine.
