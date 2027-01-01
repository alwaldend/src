## Why

The Zenbook image currently mixes the ARM64 system definition with
commands that run on the build machine. The resulting ISO ignores the
NixOS compression setting and carries unused GRUB tools.

## What Changes

- Evaluate the live module once in the flake for both builders.
- Assemble the ISO beside the module using native tools and NixOS settings.
- Keep the systemd-boot image free of the ISO module's GRUB packages.

## Capabilities

The existing Zenbook live ISO requirements stay the same.

## Impact

Only the Zenbook image, its flake wiring and its checks change.
The hardware module and published package names stay the same.
