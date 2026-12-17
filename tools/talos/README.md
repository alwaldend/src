---
title: Talos
description: Build Talos images locally and roll out patch upgrades with Bazel
---

`talos_image` runs the Sidero Labs imager and by default produces a single
`<name>.raw.xz` disk. The rule supports the `metal` and `nocloud` base
profiles. Select `amd64` (default) or `arm64` for the guest. Bazel selects
the imager for the execution platform independently of the guest architecture.

The ruleset fetches a digest-pinned Sidero Labs imager and registers it
for Linux x86-64. The same default applies in the monorepo and the standalone
module. A consumer can build a disk without declaring an OCI pull or
registering a builder.

```starlark
load("//tools/talos:defs.bzl", "talos_image")

talos_image(
    name = "disk",
    platform = "nocloud",
)
```

Use `extensions` to add guest-specific system extensions. Each entry must
supply a single-platform OCI layout matching the guest architecture. See
the [NoCloud definition](../../infra/images/defs/talos_nocloud/README.md)
for a disk with the Xen guest agent.

## Build an installer

Set `installer_base` to a single-platform OCI layout of the Sidero Labs
installer-base matching the imager version and guest architecture. The
rule uses the installer profile with the specified platform and extensions.
The packaged regctl imports the resulting archive into `<name>.oci` with
the local tag `local`. Both build actions run offline. See the
[NoCloud installer](../../infra/images/defs/talos_nocloud/README.md#publish-an-installer)
for publication.

## Override the default imager

The ruleset reads its default image, SHA-256 digest and execution platform
from `toolchains.json`. To override the defaults in a standalone workspace,
add a tag to the root `MODULE.bazel`. Replace the example image and digest
with the reference and SHA-256 digest of your imager.

```starlark
talos_imager = use_extension("//tools/talos:extensions.bzl", "talos_imager")
talos_imager.toolchain(
    image = "registry.example.org/talos/imager",
    digest = "sha256:<64 lowercase hex digits>",
    platform = "linux/amd64",
)
```

The root module's tags replace the entire default set. Supply one tag per
execution platform, either `linux/amd64` or `linux/arm64`. The ruleset
registers the toolchains automatically. In the monorepo, use the existing
`talos_imager` extension in `tools/talos/include.MODULE.bazel`.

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

## Roll out patch releases

Declare the cluster once. The generated `<name>.json` supplies the cluster
name, Kubernetes API URL and member roles to Terraform. List members in
upgrade order within each role.

```starlark
load("//tools/talos:upgrade.bzl", "talos_cluster", "talos_upgrade")

talos_cluster(
    name = "cluster",
    cluster_name = "example",
    control_planes = ["cp1", "cp2", "cp3"],
    endpoints = ["cp1.example.org", "cp2.example.org", "cp3.example.org"],
    kubernetes_endpoint = "https://api.example.org:6443",
    workers = ["worker1", "worker2"],
)

talos_upgrade(
    name = "upgrade",
    cluster = ":cluster",
    configs = [":al"],
    installer = "//images/os:installer",
)
```

On the installer target, set `inventory` to the publication JSON and map
each extension layout to its Talos runtime name with `named_extensions`.
The inventory must have one entry in `images` with a fully qualified
`repository`, a `tag` matching the pinned talosctl and a SHA-256 `digest`.
The command uses the inventory and extension names without rebuilding
the image. Set `registry_ca` on the cluster to install a private CA for
the registry named by that inventory. See the [Flux target](../../infra/flux/BUILD.bazel)
and [NoCloud installer](../../infra/images/defs/talos_nocloud/BUILD.bazel).

Supply the cluster's AL configuration. The `talos=client` injector supplies
base64-encoded `TALOS_CA`, `TALOS_CRT` and `TALOS_KEY`. The command removes
them from the child environment and assembles one in-memory context with
the declared endpoints. The first endpoint is the discovery node.
Only talosctl receives that context, through `--talosconfig /dev/stdin`.

The command runs `talosctl health`
with native discovery and reads `talosctl get members -o json`. The member
IDs and roles must match the declaration exactly. Each member must have
one distinct private IPv4 address. The command stops if the mapping changes
between reboots. The default check also verifies patch compatibility and
any pending installer digest. The check resolves the release tag. The
upgrade passes `repository@sha256:…` to match the system containerd store.
With `--apply`, the target upgrades control planes in order, then workers.
It skips current nodes and checks health, version and extensions after
each reboot. Failures stop the rollout.
