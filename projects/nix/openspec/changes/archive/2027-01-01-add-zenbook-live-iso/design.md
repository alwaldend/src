## Context

The NixOS ISO module supplies a live root and compressed store. Its EFI
menu uses GRUB. The laptop module selects systemd-boot and the UX3407NA
device tree.

## Goals / Non-Goals

Boot from USB to a local console without installing anything. Defer the
desktop, disk provisioning, signing and TPM integration.

## Decisions

Use the NixOS unified kernel image (UKI) to carry the kernel, initrd,
command line and device tree together. Place it on the same FAT partition
as systemd-boot. Share that partition between the optical and USB boot
paths. Compress the ARM64 closure with native builder tools.

## Risks / Trade-offs

The live system uses the firmware display for initial diagnostics.
Keeping the panel powered can cost battery life. A virtual machine needs
its own device tree and cannot establish physical laptop compatibility.

## USB discovery

The UX3407NA device tree connects the USB controllers to PHYs that
use NXP PTN3222 and Qualcomm SMB2370 repeaters. These links come from
the device tree, so loading the PHY modules alone misses the repeaters.
Include both drivers in the laptop initrd. The live ISO uses no TPM
services for storage and can skip waiting for TPM devices.
