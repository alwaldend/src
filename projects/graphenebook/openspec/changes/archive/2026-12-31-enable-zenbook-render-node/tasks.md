## 1. Render device

- [x] 1.1 Reproduce the denied primary-card fallback and cover it in the desktop boot test.
- [x] 1.2 Enable the VKMS render node and rebuild the kernel and USB image from the existing Android partitions.

## 2. Validation

- [x] 2.1 Check the render node and Android boot under QEMU with enforcing SELinux.
- [x] 2.2 Check SystemUI and Launcher over time and document the results and limitations.

## Verification

The previous USB image reproduced six primary-card denials for UI
threads during a local ARM64 QEMU boot. The new assertion also failed
on the saved serial log of the earlier completed boot.

Bazel applied the VKMS patch to the locked kernel. The desktop kernel
and USB tests passed. The USB build reused the Android partitions from
the previous image. Its initrd and DTB matched the originals byte for
byte. The new guest opened `/dev/dri/renderD128` with SELinux enforcing.
Neither patched boot logged the previous UI-thread denials.

## Render-node-only boot

In a separate QEMU run, Android reported boot completion and the render
node had the GPU device label. During a minute of process sampling,
SystemUI restarted and Launcher and Setup Wizard crashed. Each process
logged `TSEC_FLAG_DENY_EXECMEM` before a segmentation fault. SystemUI's
backtrace started in `[anon:swiftshader_jit]` with `vulkan.pastel.so`
below it. The window manager showed FallbackHome, then no focused window.

The software-window change follows up on these crashes. It retains
the render node for buffer imports even when ordinary windows draw
on the CPU.
