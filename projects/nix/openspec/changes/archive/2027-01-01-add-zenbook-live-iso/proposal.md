## Why

The Zenbook module supplies the boot components. Testing them on the
UX3407NA requires live media that can start without an installed system.

## What Changes

- Build a minimal ARM64 NixOS console ISO from the locked flake.
- Verify its removable boot path and document how to test the laptop.
- Include the USB repeaters during early boot and avoid waiting for a missing TPM.

## Capabilities

### New Capabilities

- `zenbook-live-iso` provides a temporary system for hardware checks.

### Modified Capabilities

None.

## Impact

The image consumes the existing laptop module and Nixpkgs pin in projects/nix.
The build does not provision disks or change firmware.
