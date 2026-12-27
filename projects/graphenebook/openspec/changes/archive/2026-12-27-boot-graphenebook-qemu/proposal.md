## Why

QEMU starts the EFI bootloader on the GrapheneBook disk, but Cuttlefish
firmware expects a second disk with verified boot settings.

## What Changes

Add a standalone persistent disk and an offline QEMU development launcher.
Keep both build outputs immutable across runs.

## Capabilities

### Modified Capabilities

- `android-image` gains the companion disk and a direct QEMU launch path.

## Impact

Linux x86-64 developers can test the boot chain with KVM and QEMU.
The full Cuttlefish launcher remains available separately.
