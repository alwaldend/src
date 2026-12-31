## Why

Android setup appeared on the UX3407NA panel, but console writes covered
it and neither built-in input device responded.

## What Changes

Keep Linux console output away from the Android display and build the
board's keyboard and touchpad drivers into the desktop kernel.

## Capabilities

### Modified Capabilities

- `android-image` covers the desktop console and input devices.

## Impact

The experimental USB kernel, its boot options, tests and instructions
change. The read-only Android partitions stay the same.
