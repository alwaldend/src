## Why

Android reports boot completion while SystemUI, Launcher and Setup Wizard
repeatedly crash. The ARM64 guest's SwiftShader JIT needs executable
memory that GrapheneOS denies to those processes.

## What Changes

Use Android's software canvas for ordinary windows and the SystemUI
wallpapers on the experimental Zenbook USB boot. Test first-run drawing
after framework startup and keep app memory protections in place.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `android-image` adds a first-run window check to the ARM64 desktop boot.

## Impact

The ARM64 desktop patch, USB boot configuration and QEMU test change.
The laptop panel still needs a separate display path.
