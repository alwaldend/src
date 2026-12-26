## Context

Talos supplies an imager containing the boot assets and filesystem tools.
The NoCloud definition already has a verified Image Factory disk.

## Goals / Non-Goals

Build compressed raw disks as Bazel artifacts. Leave template imports,
publishing, signing and machine provisioning outside this rule.

## Decisions

- Load the default image, digest and execution platform from `toolchains.json`.
  A root module can replace the default set with one extension tag per
  execution platform. Generate the same toolchain declarations for both
  paths and pass only the resolved OCI layout to the imager rule.
- The imager version comes from its own label. Each target selects the guest
  architecture, base profile and optional extension layouts independently
  of the builder.
- Run the imager in a temporary filesystem tree with private Linux user,
  mount, process and network namespaces. The formatter uses `/proc/self/fd`.
- Keep the first local build opt-in while the existing import uses its pin.

## Risks / Trade-offs

Workers must permit nested user namespaces and procfs. Validate the selected
extension and partition table independently of the compressed file hash.
Filesystem metadata can vary between builds.
