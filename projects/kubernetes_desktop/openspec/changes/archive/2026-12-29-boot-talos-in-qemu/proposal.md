## Why

The first QEMU boot used a downloaded Talos disk. Desktop experiments need
a project-owned image definition so local changes reach the guest.

## What Changes

Build an amd64 Talos disk and launch it in a disposable QEMU guest with a
virtual display and serial console. Document and test maintenance mode.

## Capabilities

### New Capabilities

- `qemu-boot` covers the project disk and its local boot workflow.

### Modified Capabilities

None.

## Impact

Only Kubernetes Desktop changes. It reuses the repository Talos imager.
Running the guest requires local QEMU, UEFI firmware and xz.
