## 1. Zenbook module

- [x] 1.1 Test the exported module against a NixOS configuration.
- [x] 1.2 Extract the ASUS files and verify them against GrapheneBook.
- [x] 1.3 Check Linux runtime firmware and the initial ramdisk.
- [x] 1.4 Document the module, verification procedure and hardware limits.

## Verification

The NixOS test failed on the missing export before implementation.
With NixOS 26.11 and Linux 7.4 on emulated ARM64 it built the firmware
tree and unpacked the initrd. Both contained the 14 ASUS files with
the same SHA-256 digests as GrapheneBook, the QCC2072 runtime and
board database, and a compressed firmware file provided by the caller.
The runtime tree also included the model's audio topology, GPU firmware
and USB4 firmware. A second configuration with redistributable firmware
enabled preserved all 14 hashes.

The flake checked offline and the documentation build passed.
No physical laptop was tested.
