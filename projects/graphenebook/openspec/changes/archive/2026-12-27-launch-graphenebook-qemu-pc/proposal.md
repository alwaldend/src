## Why

The existing QEMU launcher uses Cuttlefish firmware and two virtual disks.
We need a conventional PC to test the EFI loader and future installation media.

## What Changes

Add a separate Q35 launcher with pinned UEFI firmware, one disposable
NVMe drive, USB boot and input, standard VGA and isolated Ethernet.

## Capabilities

### Modified Capabilities

- `android-image` gains a PC firmware and device test independent of Soong.

## Impact

Developers can inspect the UEFI shell or boot local images. The two-disk
Android launcher stays available.
