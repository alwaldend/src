## 1. BIOS capsule

- [x] 1.1 Check the flake output against the file used for the manual update.
- [x] 1.2 Export the capsule on both Linux architectures and verify the laptop module.
- [x] 1.3 Document and check the extraction and USB update instructions.

Both Linux builds reproduced the UX3407NA.316 file used for the successful
USB update. Nix rejected an incorrect capsule digest in a disposable flake.
The documented commands passed with an isolated mount. A FAT32 copy also
matched the original, and the ARM64 module check output stayed unchanged.

## 2. Package layout

- [x] 2.1 Return separate `bios` and `firmware` derivations from one `bsp.nix` import.
- [x] 2.2 Verify both builders, the Linux firmware paths and the independence of the two builds.

Both BIOS derivations, the Linux firmware derivation and all 14 paths
matched the previous layout. Each recipe evaluated with the other disabled.
