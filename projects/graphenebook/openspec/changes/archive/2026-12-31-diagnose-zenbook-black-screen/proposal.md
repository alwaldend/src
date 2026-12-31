## Why

The UX3407NA display goes black during kernel initialization. A timed
restart can show that userspace ran even when the screen stays dark.

## What Changes

- Test whether preserving unclaimed clocks and power domains helps the display.
- Restart the machine 20 seconds after the USB diagnostics finish.

## Capabilities

### Modified Capabilities

- `arm64-kernel` adds a visible restart signal to Zenbook USB diagnostics.

## Impact

Only the Zenbook kernel and diagnostic initramfs change. Keep the
generic ARM64 kernel and Android desktop unchanged.
