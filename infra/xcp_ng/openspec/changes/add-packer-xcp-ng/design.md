## Context

The repository imports prepared VM images with Xen Orchestra. Future Packer
rules can use the Vates plugin to build images on XCP-ng.

## Goals / Non-Goals

Provide reproducible Packer CLI and plugin dependencies for Linux development
hosts. Packer build rules and image definitions will be developed separately.

## Decisions

- Use the existing Bazel binary toolchain rules with publisher SHA-256 digests for Linux x86-64 and ARM64.
- Expose the CLI as a runnable target and the plugin as an executable file resolved for the Bazel execution platform.

## Risks / Trade-offs

- Each dependency update requires refreshing the release archive digests for both architectures.
