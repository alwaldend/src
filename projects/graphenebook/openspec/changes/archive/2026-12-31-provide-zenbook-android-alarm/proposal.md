## Why

Android init aborted on the UX3407NA because it could not create the
auto-reboot alarm. QEMU supplied an alarm that the laptop lacks.

## What Changes

- Give the MiniDroid USB its own development kernel with a software RTC.
- Test startup without QEMU's hardware clock and keep the original
  diagnostic kernel and Android auto-reboot implementation intact.

## Capabilities

### Modified Capabilities

- `arm64-kernel` gains an awake-only alarm source for MiniDroid.

## Impact

The USB test must exercise the alarm dependency before accepting Android
readiness. Wake from suspend remains outside this development image.
