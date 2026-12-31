## Why

The Q35 PC has a single NVMe disk. Android's first-stage init needs the
desktop mount table and a way to locate the boot disk before it can
mount the logical partitions inside super.

## What Changes

Build a PC disk with serial diagnostics, the shared desktop settings and
a boot partition UUID for each slot. Preserve the ordinary desktop disk,
serial-only diagnostic disk and companion disk.

## Capabilities

### Modified Capabilities

- `android-image` gains single-disk PC boot configuration.

## Impact

Only project image assembly, validation and documentation change. The
existing desktop outputs and AVB development keys are reused. Firmware
ACPI handoff and virtual hardware integration remain separate steps.
