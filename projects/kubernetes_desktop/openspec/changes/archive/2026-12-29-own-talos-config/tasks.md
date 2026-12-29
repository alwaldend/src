## 1. Talos configuration

- [x] 1.1 Test the package-owned disk, seed and launcher argument boundary.
- [x] 1.2 Move image assembly, seed generation and all settings into the Talos package.
- [x] 1.3 Verify credentials, cache reuse, cleanup and the headless boot. Update the documented targets.

## Verification

The previous launcher rejected a disk alone and accepted configuration
arguments. Both regression tests now pass. The Talos client validated the
public machine documents. The seed test checked both configurations,
the endpoint, system disk, taint removal, owner-only permissions and
fresh tokens. Invalid patches failed without returning their contents.

The generated QEMU command received only the disk and launch flags. Two
headless boots reported both configuration sources, VirtIO graphics,
the desktop hostname and a healthy Talos API. Their machine tokens differed.
Exiting removed both guest directories and preserved the disk checksum.

The rendered site does not publish Bazel source files. The documentation
shows the Talos package path and the commands for inspecting its output.
