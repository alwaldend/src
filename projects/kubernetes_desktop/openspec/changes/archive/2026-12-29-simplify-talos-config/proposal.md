## Why

The QEMU guest reads a complete NoCloud configuration. Embedding the same
settings in the disk adds a second configuration path, and applying the
scheduling patch before the control plane exists has no effect.

## What Changes

Build the standard NoCloud disk with the existing image rule. Keep the
desktop settings, generator options and single-node patch under `talos/`.
Generate one private seed at launch in `internal/talos`.

## Capabilities

### Modified Capabilities

- `qemu-boot` will configure the guest entirely from NoCloud at launch.

## Impact

Keep the disk and launch labels. Withdraw the proposed shared imager
changes and the intermediate public configuration target. Booting an
independently configured disk is outside this prototype.
