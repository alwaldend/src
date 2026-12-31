## 1. Zenbook kernel

- [x] 1.1 Cover the ARM64 board configuration and compiled device tree with artifact checks.
- [x] 1.2 Pin upstream files and adapt the missing drivers for the locked kernel.
- [x] 1.3 Build the Image and DTB with the Zenbook configuration, verify both and document limits.

## Verification

The Bazel artifact tests passed for the generic and Zenbook ARM64 builds.
The Zenbook Image contains all 27 settings from the board fragment.
The compiled DTB matches the independently compiled board tree. Decoding
it showed the enabled PCIe controller and PHY with the NVMe regulator.
The test rejected the generic Image paired with the board DTB, an invalid
DTB header and a different board identifier.

Both kernels reached a minimal initramfs on QEMU's ARM64 virt machine,
opened Binder control and shut down. The generic Image changed only in
its GNU build ID. Both builds reported the existing module version
warnings, and QEMU logged the same debugfs warnings as the prebuilt
kernel. The smoke test used the virtual machine's device tree. It does
not verify Zenbook firmware handoff, storage detection or Android boot.
