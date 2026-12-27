## 1. PC launcher

- [x] 1.1 Test device selection, media precedence and input protection.
- [x] 1.2 Add the Q35 profile and expose it as `:qemu_pc` with pinned firmware.

## 2. Validation

- [x] 2.1 Check firmware boot, the virtual devices and input integrity with QEMU.
- [x] 2.2 Verify existing launchers and document usage and limits.

## Verification

The Q35 VM reached the UEFI shell in a window and on the serial console.
`pci`, `devices` and `map` showed Ethernet, VGA, xHCI, a USB keyboard
and one NVMe drive. A firmware variable disappeared on the next launch.
USB took precedence over NVMe with both attached. The boot media and
firmware matched their original bytes after shutdown.

The existing desktop disk reached the EFI loader's kernel handoff with
an orange boot state on Q35. The original two-disk `:qemu` reached
GrapheneOS setup with green verification. Both existing Bazel launcher
command lines matched the previous versions.
