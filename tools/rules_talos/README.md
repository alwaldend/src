---
title: Rules Talos
description: Assemble Talos boot disks locally with Bazel
---

`talos_image` runs the Sidero Labs imager and produces a single
`<name>.raw.xz` disk. The rule supports the `metal` and `nocloud` base
profiles. Select `amd64` (default) or `arm64` for the guest. Bazel selects
the imager for the execution platform independently of the guest architecture.

The ruleset fetches a digest-pinned Sidero Labs imager and registers it
for Linux x86-64. The same default applies in the monorepo and the standalone
module. A consumer can build a disk without declaring an OCI pull or
registering a builder.

```starlark
load("@rules_talos//talos:defs.bzl", "talos_image")

talos_image(
    name = "disk",
    platform = "nocloud",
)
```

Use `extensions` to add guest-specific system extensions. Each entry must
supply a single-platform OCI layout matching the guest architecture. See
the [NoCloud definition](../../infra/images/defs/talos_nocloud/README.md)
for a disk with the Xen guest agent.

## Override the default imager

The ruleset reads its default image, SHA-256 digest and execution platform
from `toolchains.json`. To override the defaults in a standalone workspace,
add a tag to the root `MODULE.bazel`. Replace the example image and digest
with the reference and SHA-256 digest of your imager.

```starlark
talos_imager = use_extension("@rules_talos//:extensions.bzl", "talos_imager")
talos_imager.toolchain(
    image = "registry.example.org/talos/imager",
    digest = "sha256:<64 lowercase hex digits>",
    platform = "linux/amd64",
)
```

The root module's tags replace the entire default set. Supply one tag per
execution platform, either `linux/amd64` or `linux/arm64`. The ruleset
registers the toolchains automatically. In the monorepo, use the existing
`talos_imager` extension in `tools/rules_talos/include.MODULE.bazel`.

The runner expects the Sidero Labs single-layer imager with a Talos
version label. It uses that release version and the image creation time.
The sandbox filesystem can affect the SELinux labels in the XFS boot
partition, so disk checksums may differ across build hosts.

## Execution requirements

The execution platform needs Linux, unprivileged user namespaces,
private mount, PID and network namespaces, and permission to mount procfs
and bind `/dev/null` inside them. The sandbox needs room for the extracted
imager, temporary partition files and the raw disk.

Bazel fetches the inputs before the action. Assembly runs offline without a
container daemon, host root access, loop devices or a running Image Factory.

Build the repository example with
`bazel build //infra/images/defs/talos_nocloud:local`.
