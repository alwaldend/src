## Why

Global NDK registration makes unrelated Bazel targets require a local Android NDK, including the installer itself.

## What Changes

Keep explicit SDK and NDK labels available. Let hosts and command lines select the NDK toolchains.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `android-build` allows native toolchain selection on demand.

## Impact

The upstream Android rules already register their SDK with an empty fallback. Keep their version settings and verify APK generation.
