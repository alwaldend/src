## Context

The pinned Cuttlefish desktop uses an x86-64 product. The Zenbook kernel
already runs MiniDroid in memory and needs a software alarm clock.

## Goals / Non-Goals

Build the full desktop userspace and test first boot on ARM64. Preserve
both existing USB images. Hardware acceleration, persistence, installation
and updates are outside this experiment.

## Decisions

Use the locked ARM64-only Cuttlefish board and shared desktop makefiles.
Exclude the x86 translation layer. Check the installed files and CPU ABI.
Use a separate USB target and extend the current RAM boot path to mount
the desktop partitions. Use software graphics for the initial experiment.

## Risks / Trade-offs

The firmware must load a multi-gigabyte initrd. Virtual HALs can expect
services the laptop lacks. Record startup milestones and distinguish a
working Android framework from output on the Zenbook panel.
