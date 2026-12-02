---
title: Talos Linux
description: Upstream Talos CLI and XCP-ng boot disk
---

[Upstream releases](https://github.com/siderolabs/talos/releases) publish the
Linux x86-64 and ARM64 executables pinned in `binary_toolchain.json`.

The `:nocloud_amd64_image` target fetches the Talos v1.14.7 NoCloud boot disk
with the `siderolabs/xen-guest-agent` extension from Image Factory. See the
[XCP-ng template workflow](../../infra/xcp_ng/README.md#talos-template).
