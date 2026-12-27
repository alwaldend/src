## 1. Companion disk

- [x] 1.1 Test the GPT, environment, bootconfig and AVB chain.
- [x] 1.2 Implement deterministic assembly and expose `:persistent_disk`.

## 2. QEMU

- [x] 2.1 Test launcher arguments, device placement and disposable state.
- [x] 2.2 Wire `:qemu` to the firmware and both disks.
- [x] 2.3 Probe boot with KVM, check image integrity and document results.

## Verification

`:persistent_disk_test` verified both signed partitions. An independent
build produced identical bytes. The raw disk and EFI partition matched
the previous build after QEMU ran. Local KVM probes used the previously
built desktop images. Firmware reported green verification with no missing
partitions. Android reported `sys.boot_completed=1` and displayed the
GrapheneOS welcome screen. Selecting Next opened the location page.
