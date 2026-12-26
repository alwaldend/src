## 1. Package the kernel

- [x] 1.1 Add a regression test for the packaged kernel.
- [x] 1.2 Build boot.img from the locked emulator prebuilt with Android's tools.

## 2. Verify startup

- [x] 2.1 Inspect the header and test the recovered kernel in QEMU.
- [x] 2.2 Document the build, verification and boot limits.

## Verification

The local checkout matched the manifest and both patches. The regression
test first failed on the missing boot target, then passed against the
packaged kernel. Android's unpacker reported header v4, a 27,272,704-byte
kernel and an empty ramdisk. The SHA-256 of boot.img was
`ee43335cc127e92f96b509e8bd4240d75eefc0228918c20187a4fe43beff1cdf`.

For the boot probe, the retained Ninja graph built `init_first_stage` in
282 steps with eight jobs. A separate local test ramdisk used that init,
the Android ramdisk node list, the 6.18 virtio PCI legacy and modern
helpers, virtio PCI and block drivers, and a first-stage fstab mounting
`/dev/block/vda` read-only as ext4 on `/system`.

The checkout's x86-64 QEMU ran the unpacked kernel with that ramdisk and
the verified GSI as a read-only virtio disk. Linux 6.18.67 loaded the four
modules. Init mounted the disk, switched root and ran `/system/bin/init`.
Android rebooted at SELinux setup because the GSI has no vendor policy.
A compatible vendor partition and default fstab are needed to proceed.
This probe did not exercise verified boot or start a desktop.
