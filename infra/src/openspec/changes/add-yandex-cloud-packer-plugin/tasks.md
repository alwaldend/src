## 1. Package the plugin

- [x] 1.1 Pin and verify the publisher's Linux x86-64 and ARM64 archives.
- [x] 1.2 Register the Bazel toolchain, regenerate module metadata, and build
      the plugin target.

## 2. Verify Packer discovery

- [x] 2.1 Document local installation and verify that pinned Packer discovers
      the installed plugin for a minimal Yandex template.
- [x] 2.2 Pass the focused OpenSpec and Buildifier checks.

Both release archives matched the publisher's SHA-256 manifest. On Linux
x86-64, the Bazel output reported version 1.1.3, Packer installed and resolved
it, and `packer inspect` recognized the template's `yandex` source.
