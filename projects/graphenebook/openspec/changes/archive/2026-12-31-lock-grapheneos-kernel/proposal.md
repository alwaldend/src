## Why

GrapheneOS publishes its kernel source separately from the Android platform.
A standalone Git pin requires manually copying the release's source revision.

## What Changes

Generate a checked-in kernel lock from the release manifest and build from it.

## Capabilities

### Modified Capabilities

- `source-lock` covers the ARM64 kernel independently of the platform.

## Impact

The kernel keeps its release, toolchain and configuration.
