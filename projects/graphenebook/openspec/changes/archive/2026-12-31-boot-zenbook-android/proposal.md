## Why

The Zenbook boots the diagnostic kernel and finds the internal drive.
The next step is to run Android userspace on that kernel from USB.

## What Changes

- Build the pinned ARM64 MiniDroid product with the existing Soong worker.
- Load Android from the EFI volume into memory and test the boot in QEMU.
- Preserve the standalone hardware diagnostics and the x86 desktop.

## Capabilities

### Modified Capabilities

- `android-image` gains a separate ARM64 Android USB boot path.

## Impact

Use the existing Android checkout, kernel, EFI image builder and ARM64
virtual machine. Keep installation and desktop graphics out of scope.
