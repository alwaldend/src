## 1. Separate the live system and image

- [x] 1.1 Reproduce the unused GRUB payload with a failing ISO check.
- [x] 1.2 Split the module and assembler, verify that both builders share the ARM64 system and check that changing the NixOS compression setting changes the store.

## 2. Verify the image

- [x] 2.1 Build the image and run the ISO and hardware checks to verify the boot files, driver coverage and GRUB removal.

## Evidence

The ISO check found both GRUB packages in the original SquashFS and
neither in the rebuilt image. The only commands removed from the live
system were the 27 GRUB tools. The ISO shrank by 17.1 MiB.

Both builder outputs select the same ARM64 system. Overriding the
compression level from 6 to 8 changed the SquashFS command while keeping
that system unchanged. Rebuilding the UKI, SquashFS and ISO offline
reproduced the same bytes.

The ISO and hardware checks passed. ARM64 QEMU booted a USB copy with
its virtual device tree and serial console. It reached a root shell
with systemd-boot, systemd-stub, a read-only ISO, a tmpfs root and zero
failed units. Physical USB discovery still needs a Zenbook retest.
