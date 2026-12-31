## 1. ARM64 kernel

- [x] 1.1 Add an image test and demonstrate rejection of the stock prebuilt.
- [x] 1.2 Pin and verify the source revision against the GrapheneOS release manifest.
- [x] 1.3 Add the Bazel build and compile the kernel with the development configuration.

## 2. Validation

- [x] 2.1 Inspect the Image and run the artifact test and affected package checks.
- [x] 2.2 Document the command, output, tool dependencies and differences from the release kernel.

## Verification

The 2026121000 kernel manifest and Git release tag select the same
6.18.67 source commit as the ARM64 prebuilt. The artifact test rejected
the x86-64 kernel header and the stock ARM64 release string.

The first sandbox run exposed a required `Documentation/Kconfig` input.
The source filegroup now includes that directory. A host-tool probe changed
the embedded pahole version from 0 to 131 with BTF disabled. Fixing the
version at 0 removed this variation. The focused KVM and certificate build
produced ARM64 code and an empty signing certificate with the revised profile.

The sandboxed Bazel build used the existing checkout for the locked
Android tools. The Image test passed. A repeat build reused the
33,298,944-byte output with SHA-256
`62d7437db7c3ed119a49498a6d6bb03f26ebae8715846f6a0c1cb999844be001`.

Under QEMU ARM64 `virt` with TCG, a temporary initramfs reached PID 1
on `6.18.67-graphenebook-4k`, mounted BinderFS, opened binder-control
and powered off. The stock ARM64 prebuilt passed the same probe.
Both logged two warnings from the interconnect driver's attempt to
create writable debugfs strings. This check covers neither the Zenbook
nor the Android desktop.
