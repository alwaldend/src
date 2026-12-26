---
title: Talos NoCloud
---

The `:image` target used by the [XCP-ng template workflow](../../../xcp_ng/README.md#talos-template)
points to `:local`. Bazel assembles the amd64 NoCloud disk from the
[Talos imager](../../../../tools/talos/README.md) and the Xen guest agent
pinned in `include.MODULE.bazel`.

Run `bazel build //infra/images/defs/talos_nocloud:local` to produce
`bazel-bin/infra/images/defs/talos_nocloud/local.raw.xz` without uploading it.
See the [execution requirements](../../../../tools/talos/README.md#execution-requirements)
for the Linux builder.

## Publish an installer

The installer and boot disk share the imager and Xen guest agent. Pin the
linux/amd64 installer-base manifest for the same Talos release in
`include.MODULE.bazel`. Build the installer and review its version, boot
assets and digest before updating `images.json`. The digest is the single
manifest in `bazel-bin/infra/images/defs/talos_nocloud/installer.oci/index.json`.

```sh
bazel build //infra/images/defs/talos_nocloud:installer
bazel test //infra/images/defs/talos_nocloud:installer_test
bazel run //infra/images/defs/talos_nocloud:publish
```

Publication uses the [Images AppRole](../../approle/README.md) to copy the
local layout to Forgejo and verify its digest. A cluster owner can use the
same inventory for [Talos upgrades](../../../../tools/talos/README.md#roll-out-patch-releases).
Publishing leaves running nodes unchanged.
