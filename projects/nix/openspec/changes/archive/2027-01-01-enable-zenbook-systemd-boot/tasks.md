## 1. UEFI boot

- [x] 1.1 Test the ARM64 loader and device tree without selecting a loader in the test.
- [x] 1.2 Enable systemd-boot and document the EFI partition.
- [x] 1.3 Verify the installed files on a disposable EFI partition.

The ARM64 check caught GRUB before the module enabled systemd-boot.
NixOS installed both EFI loaders, the kernel, initrd and UX3407NA device
tree on a disposable disk in QEMU. Each file matched the Nix build.
Physical boot remains unverified.
