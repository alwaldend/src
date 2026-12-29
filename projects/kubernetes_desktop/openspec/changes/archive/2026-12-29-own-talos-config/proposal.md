## Why

The root declares the disk and the QEMU command assembles the control
plane. Changing Talos settings requires editing the launcher.

## What Changes

Move the image target, machine settings and private seed generation
into the project's Talos package. Give the launcher a single disk argument.

## Capabilities

### Modified Capabilities

- `qemu-boot` will build the disk in the Talos package and inject fresh credentials at launch.

## Impact

The build label becomes `//projects/kubernetes_desktop/talos:disk`.
The QEMU run label stays the same.
