## Why

Android's EFI bootloader can accept Fastboot over TCP before Linux starts.
The current PC profile leaves the firmware without a usable network
transport, so Fastboot exits immediately.

## What Changes

Add an opt-in Fastboot mode to `:qemu_pc` for Android boot media. Enter
the bootloader automatically and expose a loopback TCP endpoint for the
host Fastboot client.

## Capabilities

### Modified Capabilities

- `android-image` gains a disposable Fastboot session on the Q35 PC.

## Impact

Use the existing QEMU, iproute2 and Linux namespace support. Keep the
default PC offline and preserve original images. No system service or
persistent host network changes are required.
