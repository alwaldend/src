## 1. Boot media

- [x] 1.1 Check the USB image layout, payloads and the Zenbook boot configuration.
- [x] 1.2 Build a static ARM64 diagnostic init and a reproducible initramfs.
- [x] 1.3 Package the EFI kernel, DTB and initramfs into a GPT disk.
- [x] 1.4 Exercise the EFI path in QEMU and document the hardware test boundary.

## Verification

The original kernel failed the boot argument and console checks. The
updated kernel passes them. The disk test rejected a changed DTB and an
invalid EFI partition type. Reassembling the disk from the built inputs
produced the same 67,174,400 bytes.

ARM64 EDK2 started the USB fallback executable. The test recorded the
marked virtual device tree model, Binder control, an emulated NVMe
namespace and the ready marker in `serial.log`. A separate QEMU run
with the PL011 disabled showed the results on the EFI framebuffer.
Both used disposable copies with virtual device trees. Boot on the
physical UX3407NA remains unverified.
