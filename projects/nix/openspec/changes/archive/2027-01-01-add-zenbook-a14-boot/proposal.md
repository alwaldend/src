## Why

The UX3407NA needs a matching device tree and early drivers to reach
its storage and input devices. Selecting the caller's latest kernel
can change the boot files when a different system imports the module.

## What Changes

- Pin the Nixpkgs release used by the installer and select Linux 7.4.
- Select the Zenbook A14 device tree and include early drivers.
- Build the ARM64 check from the flake lock and document reproducible
  input selection in the repository Nix skill.

## Capabilities

### New Capabilities

- `zenbook-boot` supplies shared UX3407NA kernel and initrd settings.

## Impact

The flake supplies the module's kernel and firmware packages. Images
retain control of their bootloader and kernel parameters.
