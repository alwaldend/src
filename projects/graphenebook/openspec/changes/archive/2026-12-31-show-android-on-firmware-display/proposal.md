## Why

Android reaches the welcome screen while the Zenbook panel shows Linux
logs. The current boot test sees only Android's virtual display.

## What Changes

Route Android graphics to the firmware display on the experimental USB
image. Exercise that output on QEMU and capture what a user would see.

## Capabilities

### Modified Capabilities

- `android-image` checks the firmware screen during desktop startup.

## Impact

The Zenbook desktop boot path, ARM64 boot test and documentation change.
The work reuses the firmware's display mode and the existing Android build.
