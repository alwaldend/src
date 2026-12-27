## 1. Diagnose the reset

- [x] 1.1 Reproduce the silent reset and isolate the first startup failure.
- [x] 1.2 Cover the diagnostic image and incompatible inputs with tests.

## 2. Enable serial diagnostics

- [x] 2.1 Build the opt-in disk with a signed serial boot image and unchanged desktop inputs.
- [x] 2.2 Verify the disk and launchers under KVM and document the trace and limitations.

## Verification

The original Q35 guest reset after the EFI handoff with no Linux messages.
The diagnostic disk enabled both serial consoles. Linux enumerated 19
partitions on NVMe. First-stage init could not select an fstab, exited and
triggered a kernel panic. A separate disposable probe with only the fstab
suffix added reached the lookup of /dev/block/by-name/super, which failed.
The diagnostic disk retains the original mount configuration.

The seven image, builder and launcher tests passed with the previously
built desktop inputs. The boot signature, metadata and kernel matched
expectations. Comparing the complete disks showed that only boot_a and
boot_b changed. The original two-disk guest reached GrapheneOS setup with
green development verification.
