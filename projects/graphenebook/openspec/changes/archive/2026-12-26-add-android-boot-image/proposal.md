## Why

The generic x86-64 system image omits the kernel. The locked Android release
already provides a kernel for its x86-64 emulator.

## What Changes

- Build a development boot image from the existing kernel prebuilt.
- Check the payload against the original kernel and test it in QEMU.

## Capabilities

### Modified Capabilities

- `android-image` gains an independently buildable boot image.

## Impact

GrapheneBook uses the existing checkout and Android boot tools. The system
image and its Soong build remain unchanged.
