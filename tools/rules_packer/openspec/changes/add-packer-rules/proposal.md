## Why

Image definitions need a shared Bazel entry point for Packer commands. The
repository already pins Packer and the XenServer and Yandex Cloud plugins.

## What Changes

- Add executable and test rules for Packer templates, data, and local plugins.
- Provide command maps for explicit builds and offline formatting and validation.
- Fetch pinned XenServer and Yandex Cloud plugin archives through a Packer
  Bzlmod extension and preserve the existing monorepo plugin labels.

## Capabilities

### New Capabilities

- `packer-execution`: Run Packer from Bazel with declared inputs and plugins.

### Modified Capabilities

None.

## Impact

Adds `tools/rules_packer` and migrates two existing plugin packages to its
extension. The existing CLI and plugin releases are preserved.
