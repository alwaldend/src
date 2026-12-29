## Why

The development cluster applies an empty desktop namespace. We need a
single GNOME session that can drive the QEMU display and accept input.

## What Changes

Build a local Ubuntu GNOME image, make it available to the guest and
include one desktop workload in the development Kustomization. Exercise
the session in the disposable VM and preserve isolated Talos boots.

## Capabilities

### New Capabilities

- `gnome-session` provides the development desktop on the guest display.

## Impact

This affects the local launcher, image inputs and development manifests.
The trusted desktop needs guest device access. Keep the Talos image
reusable and credentials private. No remote publication of the image,
persistent installation, application isolation or offline bootstrap.
