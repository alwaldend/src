## Context

The working U-Boot profile supplies Linux serial arguments from a companion
disk. Stock OVMF does not load that environment. Experiments on temporary
overlays showed that the pinned EFI loader passes the Android v4 boot header's
command line to Linux and ignores the same option in a vbmeta descriptor.

## Goals / Non-Goals

Capture the boot from the first Linux messages through Android init on the
existing NVMe guest. Preserve the stock disk, blank PC and Cuttlefish paths.
Changing mount settings or establishing firmware trust is separate work.

## Decisions

Build a separate diagnostic disk with the same assembly rule. Replace only
the two copies of the desktop boot image. Share the serial arguments with
U-Boot and leave the PC's ACPI configuration alone. Sign the changed boot
partition with the pinned development key already chained by vbmeta.
Reuse the existing desktop outputs without a new Soong configuration.

## Risks / Trade-offs

The diagnostic disk takes another disk assembly action. Restrict changes to
the known boot header and signing format. Check signatures, partition layout
and kernel bytes, and reject incompatible inputs. The firmware still reports
an unlocked device. Test the actual serial log because QEMU can exit with
status zero on a guest panic.
