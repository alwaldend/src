## 1. Boot configuration

- [x] 1.1 Exercise the kernel, board device tree and early drivers in an ARM64 flake check.
- [x] 1.2 Lock Nixpkgs and use the pinned kernel and firmware in the module.

## 2. Verification

- [x] 2.1 Build the check without a host channel and inspect the device tree, drivers and firmware.
- [x] 2.2 Document the locked inputs, update repo-nix and validate the project and skill.

## Verification

The original module selected Linux 6.18.71 and had no standalone check.
The locked check passed offline with an empty Nix search path under
ARM64 emulation. A separate caller using 6.18.71 still selected 7.4
through the module. Its device tree matched the kernel's UX3407NA file.

With the default initrd module list disabled, the check resolved all
12 board drivers and the consumer's UAS driver. Both firmware trees
matched GrapheneBook's 14 ASUS checksums. Physical boot remains untested.

The rendered documentation, skill validation and offline Promptfoo
configuration checks passed. Nix owns the generated lock file, which
Prettier could not parse. The formatter check passed after applying
the repository's generated lock file convention.
