## Context

The locked Android checkout contains prebuilt kernels. The GrapheneOS
kernel manifest identifies the matching source and compiler version.

## Goals / Non-Goals

Produce a development Image from source with the existing Android toolchain.
Boot media, device trees, vendor modules and production signing are separate work.

## Decisions

Pin the exact release commit. Use the kernel's own Kbuild and ARM64
GKI configuration with an explicit development fragment. Run out of tree
under Bazel, using a distinct local version. Test the actual header,
banner and embedded configuration so that a prebuilt cannot pass by accident.

## Risks / Trade-offs

The development build does not promise release binary or module ABI parity.
Document configuration differences. No successful compile proves hardware support.

Disabling modules broke compilation of the ARM64 protected KVM code,
which needs the module declarations for `pkvm_device_ops`. Keep modules
and signature enforcement enabled. The Image has no module signing key.
Use the existing OpenSSL dependency for Kbuild's host tools. Use
`genksyms` and omit Rust and debug information to avoid adding the
release's Rust, DWARF and BTF tools to this development build.
