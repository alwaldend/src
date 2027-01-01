## Why

The UX3407NA panel still goes black after device discovery with
native modesetting enabled. The laptop project's working configuration
limits the internal display link to 2.7 Gbit/s per lane.

## What Changes

Limit the internal eDP link in the live image and check the device tree
in the bootable ISO.

## Capabilities

### Modified Capabilities

- `zenbook-live-iso` limits the internal panel's link rate.

## Impact

Only the UX3407NA live ISO uses the limit. The reusable module and
external display connectors keep their kernel defaults.
