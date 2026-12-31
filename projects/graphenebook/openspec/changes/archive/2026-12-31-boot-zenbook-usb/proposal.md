## Why

The UX3407NA kernel and device tree need a way to boot from removable
media and report hardware discovery before Android is available.

## What Changes

Package the ARM64 EFI stub, board device tree and a minimal diagnostic
initramfs in a raw GPT image. Exercise the USB boot path under ARM64 UEFI.

## Capabilities

### Modified Capabilities

- `arm64-kernel` adds a removable boot image for the Zenbook.

## Impact

Use existing kernel and Android tools. The image is for diagnostics and
does not install Android, write to internal disks or change x86 targets.
