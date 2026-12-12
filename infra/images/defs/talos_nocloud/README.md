---
title: Talos NoCloud
---

The `:image` target fetches the Talos v1.14.7 NoCloud boot disk from Image
Factory with the `siderolabs/xen-guest-agent` extension. See the
[XCP-ng template workflow](../../../xcp_ng/README.md#talos-template).

## Build locally

Run `bazel build //infra/images/defs/talos_nocloud:local` to assemble
`bazel-bin/infra/images/defs/talos_nocloud/local.raw.xz` with the Xen guest
agent. [Rules Talos](../../../../tools/rules_talos/README.md) supplies the
default imager. This definition pins the guest agent in `include.MODULE.bazel`.

The XCP-ng import continues to use `:image`. Building `:local` does not
publish a disk or change a template.
