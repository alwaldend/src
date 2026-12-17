## Why

Building a Talos boot disk currently requires a preassembled Image Factory
download. Local assembly lets a Bazel target choose extensions without
deploying a VM or contacting an image service during the build.

## What Changes

- Add a reusable Talos disk rule and Linux execution tool.
- Package the rolling patch command for consumers with their own topology, registry and extensions.
- Supply a locked default imager for local and standalone builds. Allow a root
  module to select a different image, digest and execution platform.
- Exercise the rule on the NoCloud definition with the Xen guest agent.
- Preserve the existing XCP-ng import and publication paths.

## Capabilities

### New Capabilities

- `talos-disk-build` builds a disk from declared imager and extension inputs.

## Impact

Bazel fetches two approved Sidero Labs OCI inputs by digest. Local builds
need unprivileged Linux namespaces and temporary space for the raw disk.
