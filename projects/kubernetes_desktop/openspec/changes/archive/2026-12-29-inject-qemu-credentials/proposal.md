## Why

The per-node exporter rebuilds Talos for every launch and produces a disk
that contains private keys. QEMU should reuse the base image.

## What Changes

Build a credential-free NoCloud disk with public desktop settings. Generate
fresh credentials for each disposable guest and supply them at launch.

## Capabilities

### Modified Capabilities

- `qemu-boot` will cover a cached disk and per-launch configuration.

## Impact

The disk target becomes a build action. The QEMU target keeps its interface.
