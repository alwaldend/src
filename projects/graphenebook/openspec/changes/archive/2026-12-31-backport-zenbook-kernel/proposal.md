## Why

The GrapheneOS 6.18 tree has some Snapdragon X2 drivers but lacks the
UX3407NA device tree and the PCIe PHY for the SSD.

## What Changes

Build a Zenbook ARM64 Image and matching DTB from the existing source lock.
Reuse upstream Linux 7.4 and 7.2 files and carry the 6.18 adaptations locally.

## Capabilities

### Modified Capabilities

- `arm64-kernel` adds a Zenbook hardware configuration and device tree.

## Impact

Keep the generic development kernel and desktop available. Hardware boot,
installation, peripheral bring-up and OTA updates remain separate work.
