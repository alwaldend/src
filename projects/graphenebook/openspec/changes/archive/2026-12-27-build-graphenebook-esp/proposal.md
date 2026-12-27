## Why

The desktop partition set omits the EFI System Partition (ESP). A disk
builder needs a FAT image containing the x86-64 Android loader.

## What Changes

Build and check the ESP independently of the desktop images.

## Capabilities

### Modified Capabilities

- `android-image` gains an x86-64 EFI System Partition.

## Impact

GrapheneBook uses the existing Android and Cuttlefish pins. The development
launcher and other image targets are unchanged.
