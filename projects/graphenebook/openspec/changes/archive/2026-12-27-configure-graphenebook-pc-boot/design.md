## Context

The working QEMU guest reads instance settings from its second drive.
The PC uses a single NVMe disk with no fixed PCI address. The desktop
boot image has an empty version 4 command line and uses a chained AVB
signature. The vendor boot partition is hashed by top-level vbmeta.

## Goals / Non-Goals

Reach second-stage init with the existing desktop artifacts. Leave the
firmware handoff, graphics and service emulation to subsequent work.

## Decisions

Give the PC its own disk target. Reuse the GPT writer's deterministic
partition GUIDs, the shared QEMU settings and the serial image signing
path. Sign independent copies of boot for A and B. Use the Android kernel
command line for these simple key-value settings so the existing vendor
boot and top-level vbmeta images remain intact.

## Risks / Trade-offs

The command line has 1,536 bytes including the terminator. Reject
conflicting settings or overflow. Check the addresses against the actual
GPT and validate signatures using the public development key. The PC
still needs ACPI for the GrapheneOS wake alarm after the first mount.
