## Context

Both builders target the same ARM64 system. The pinned ISO module
provides the live filesystem, but its EFI image uses GRUB.

## Goals / Non-Goals

Keep one configuration and preserve the existing USB layout. Keep the
assembly helper local until another image needs it.

## Decisions

Let NixOS supply the store contents, compression and UKI configuration.
Use the builder's ukify to avoid running the ARM64 Python wrapper under
emulation. Keep one EFI partition for GPT and El Torito. Remove only the
GRUB packages from the live system so other modules can add packages.

## Risks / Trade-offs

Changes to the pinned ISO module could alter the live closure. Inspect
the actual store and boot files and compare the ARM64 system selected
by both builders.
