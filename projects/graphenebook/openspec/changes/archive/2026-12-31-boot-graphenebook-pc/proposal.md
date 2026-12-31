## Why

Android on the single-disk PC now mounts its system partition, but
Linux cannot find the ACPI root pointer. GrapheneOS reboots when its
wake alarm fails. The Cuttlefish desktop also expects graphics and
control devices that a generic VGA PC lacks.

## What Changes

Ship a PC-only EFI entry point that exposes the firmware ACPI tables
and starts the pinned Generic Bootloader. Provide a one-command Q35
Android launch with the existing virtual GPU and control channels.
Keep the single NVMe disk, ordinary PC probes, Fastboot and two-disk
guest available.

## Capabilities

### Modified Capabilities

- `android-image` gains a complete Q35 development boot.

## Impact

Only GrapheneBook packaging and local VM development change. The
existing Android checkout contains the firmware headers and tools.
OS updates, installation media and physical hardware remain out of scope.
