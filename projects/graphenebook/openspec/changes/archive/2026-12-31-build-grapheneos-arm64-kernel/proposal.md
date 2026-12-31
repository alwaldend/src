## Why

The desktop packages a prebuilt x86 kernel. To work on ARM64 device support
we need to compile and inspect the kernel corresponding to our GrapheneOS release.

## What Changes

- Build the GrapheneOS ARM64 kernel with a separate Bazel target.
- Check the resulting image architecture, release and configuration.

## Capabilities

### New Capabilities

- `arm64-kernel` provides a source-built GrapheneOS kernel for development.

## Impact

The target adds a source pin for the existing GrapheneOS kernel.
The desktop, boot partition and firmware targets keep their current inputs.
