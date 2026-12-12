## Why

Packer builds in Yandex Compute Cloud require the Yandex plugin. The repository
packages Packer and its XenServer plugin, so Yandex image templates currently
need a separately acquired plugin.

## What Changes

- Package HashiCorp's Yandex plugin with checksum-pinned Linux release archives.
- Document how to install the Bazel-built plugin into a Packer plugin directory.

## Capabilities

### New Capabilities

- `packer-yandex-plugin` provides the pinned Yandex Compute Cloud builder.

### Modified Capabilities

None.

## Impact

The root Bazel workspace gains an internal plugin target for Linux x86-64 and
ARM64. Acceptance requires Packer to discover the builder from the Bazel output.
