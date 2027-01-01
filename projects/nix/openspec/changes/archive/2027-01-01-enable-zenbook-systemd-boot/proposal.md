## Why

The Zenbook needs a UEFI bootloader that passes its board device tree
to Linux.

## What Changes

Enable systemd-boot in the existing UX3407NA module. Verify the ARM64
loader and device tree using the module's own boot settings.

## Capabilities

### Modified Capabilities

- `zenbook-boot` selects systemd-boot.

## Impact

The consuming system supplies its EFI partition and root filesystem.
