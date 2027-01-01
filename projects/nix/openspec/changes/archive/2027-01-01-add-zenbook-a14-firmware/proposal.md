## Why

The UX3407NA needs ASUS board firmware alongside the files distributed
with Linux. Installed systems and standalone images need the same set.

## What Changes

- Export a NixOS module for the ASUS Zenbook A14 UX3407NA.
- Extract the verified board files and supply early and runtime firmware.

## Capabilities

### New Capabilities

- `zenbook-firmware` supplies the firmware when a system imports the module.

## Impact

The module uses the consuming system's Nixpkgs and the existing ASUS
download. No image, host configuration or device is changed by default.
