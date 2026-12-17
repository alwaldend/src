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
