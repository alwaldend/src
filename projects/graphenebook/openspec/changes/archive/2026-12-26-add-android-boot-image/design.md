## Context

The Android 17 generic product sets `TARGET_NO_KERNEL`. The same checkout
includes the kernel used by the x86-64 Goldfish emulator and Bazel targets
for the Android boot image tools.

## Goals / Non-Goals

Build and exercise the kernel independently. A production signing chain,
vendor services, a desktop installer and a graphical Android session are
outside this kernel test.

## Decisions

Use Android's version 4 boot format with a separate ramdisk. Declare the
prebuilt as a Bazel input and use the upstream packer. This keeps the kernel
build independent of Soong state and allows QEMU to use the unpacked kernel.

## Risks / Trade-offs

The emulator kernel expects matching loadable modules for virtio storage.
Unpacking verifies the kernel bytes. A separate QEMU check exercises kernel
startup and identifies what the guest still needs.
