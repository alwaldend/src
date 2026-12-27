## Why

With the desktop disk attached to the Q35 PC, QEMU reports a guest
reset after the Android EFI loader attempts to start the kernel.
The serial log ends at handoff, before Linux can report the cause.

## What Changes

Enable early kernel diagnostics on the PC boot path and document the first
failure observed with the desktop disk. Keep the existing boot profiles
usable and preserve the original images.

## Capabilities

### Modified Capabilities

- `android-image` gains serial diagnostics for the desktop disk on Q35.

## Impact

Developers can investigate PC startup before working on device configuration
or the firmware trust chain. No hardware installation is involved.
