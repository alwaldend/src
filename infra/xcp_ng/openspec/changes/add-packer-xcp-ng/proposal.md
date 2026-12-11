## Why

Make reproducible Packer tooling available for future XCP-ng image build rules.

## What Changes

- Pin the HashiCorp Packer CLI and Vates XCP-ng plugin release archives in Bazel.
- Expose Bazel targets for the CLI and the plugin executable.

## Capabilities

### Modified Capabilities

- `infra-xcp-ng` gains checksum-pinned Packer dependencies.

## Impact

The dependency targets are available to repository packages that implement
Packer build rules.
