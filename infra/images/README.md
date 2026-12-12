---
title: Images
date: 2026-12-11
description: Pinned base images for infrastructure
---

`infra/images` owns the upstream base image pins and publication targets.
The project provides a dedicated [Vault AppRole](approle/README.md).
The `//infra/images:vault` target uses the same identity as the publishers.

Complete the [Yandex Cloud setup](yc/README.md) before publishing Fedora Cloud.

## Image definitions

Each directory under `defs/` owns its upstream pin and Bazel image targets.

- [Fedora Cloud](defs/fedora_cloud/README.md)
- [Talos NoCloud](defs/talos_nocloud/README.md)
- [TrueNAS SCALE](defs/truenas_scale/README.md)
- [XCP-ng](defs/xcp_ng/README.md)

## Use a base image

The [Fedora Cloud publication target](defs/fedora_cloud/README.md#publish-to-yandex-cloud)
registers the pinned disk in Compute Cloud without changing the guest filesystem.

For XCP-ng, follow the [template import instructions](../xcp_ng/README.md#template-import).
Use `//infra/xcp_ng:xo_import_template` for Fedora Cloud or
`//infra/xcp_ng:xo_import_talos_template` for Talos NoCloud.
