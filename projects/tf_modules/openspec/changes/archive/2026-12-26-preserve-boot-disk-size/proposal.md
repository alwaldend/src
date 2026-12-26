## Why

The existing LAN ingress boot disk is 5122 MiB. Rounding its capacity to
whole GiB would require a disk change during VM adoption.

## What Changes

Allow boot disk sizes expressed in GiB with whole MiB precision.

## Capabilities

- Modify `xenorchestra-vm` to preserve existing boot disk capacities.

## Impact

Keep the 20 GiB default and all data disk settings unchanged.
