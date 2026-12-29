## Why

The QEMU target currently stops at maintenance mode. Desktop development
needs editable Talos settings that take effect on every boot.

## What Changes

Supply a single-node control plane configuration and desktop device rules
through a local NoCloud seed. Generate fresh credentials per guest.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `qemu-boot` will boot a configured Talos node from the project disk.

## Impact

The project reuses the pinned Talos CLI and QEMU's virtual FAT drive.
The disposable guest still has isolated networking.
