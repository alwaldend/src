---
title: Images
date: 2026-12-11
description: Pinned base images and OCI mirrors for infrastructure
---

Each publishable definition under `defs/` declares a `:publish` target using
`images_yc_publish` for a disk and image family or `images_oci_publish` for a
pinned OCI inventory. Both rules live in `//infra/images/defs:publish.bzl`.
The `config` attribute selects the destination's AL configuration.
`bazel build` prepares the executable and its inputs. `bazel run` authenticates
and publishes to the configured destination.

The project provides a dedicated [Vault AppRole](approle/README.md).
The `//infra/images:vault` target uses the same identity as the publishers.

Complete the [Yandex Cloud setup](yc/README.md) before publishing Fedora Cloud.

## OCI images

The [artifact mirror](../../tools/artifact_mirror/README.md) stages complete
OCI indexes under `out/artifact-mirror` and verifies their digests before
and after publication. Each `images.json` pins a release group.

| Upstream                 | Image package                       |
| ------------------------ | ----------------------------------- |
| cert-manager             | `//infra/images/defs/cert_manager`  |
| Flux CLI and controllers | `//infra/images/defs/flux`          |
| Flux Operator            | `//infra/images/defs/flux_operator` |
| Traefik                  | `//infra/images/defs/traefik`       |

Each package has one `:publish` command. It uses `//infra/images/forgejo:al`
to authenticate with the Images AppRole. For example, stage the Flux images
and publish them to `forgejo.alwaldend.com/alwaldend/<image>:<tag>`.

```sh
bazel run //infra/images/defs/flux:publish
```

Before the first push, apply the reviewed [Images AppRole](approle/README.md),
[Vault groups](../vault/tf/README.md) and [Forgejo teams](../forgejo/tf/README.md)
in that order. Publish the [Helm charts](../../third_party/README.md#mirror-release-artifacts)
separately.

For the locally built Talos installer, see [NoCloud publication](defs/talos_nocloud/README.md#publish-an-installer).

## Base images

Each base image directory under `defs/` owns its upstream pin and Bazel targets.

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
