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
and after publication. Upstream mirror inventories pin their source digests.

| Upstream                 | Image package                          |
| ------------------------ | -------------------------------------- |
| cert-manager             | `//infra/images/defs/cert_manager`     |
| External Secrets         | `//infra/images/defs/external_secrets` |
| Flux CLI and controllers | `//infra/images/defs/flux`             |
| Flux Operator            | `//infra/images/defs/flux_operator`    |
| Harbor                   | `//infra/images/defs/harbor`           |
| MetalLB                  | `//infra/images/defs/metallb`          |
| Traefik                  | `//infra/images/defs/traefik`          |

Each upstream mirror package has one `:publish` command. It uses `//infra/images/forgejo:al`
to authenticate with the Images AppRole. For example, stage the Flux images
and publish them to `forgejo.alwaldend.com/alwaldend/<image>:<tag>`.

```sh
bazel run //infra/images/defs/flux:publish
```

Before the first push, apply the reviewed [Images AppRole](approle/README.md),
[Vault groups](../vault/tf/README.md) and [Forgejo teams](../forgejo/tf/README.md)
in that order. Publish the [Helm charts](../../third_party/README.md#mirror-release-artifacts)
separately.

Local builds include the [Blender worker](../blender/image/README.md) and the
[Talos NoCloud installer](defs/talos_nocloud/README.md#publish-an-installer).

## Local image publication

For Ubuntu, Blender, the [ComfyUI worker](../comfyui/image/README.md)
and the [llama.cpp worker](../llama/image/README.md), `images.json` lists fully qualified tags.
Bazel generates `:publish_inventory` from those tags and the single manifest
digest in the OCI layout. The Ubuntu pull remains pinned in its module declaration.
Run `:publish` to publish the Forgejo tags or `:publish_dockerhub` for Docker Hub.
Each command uses only the credentials for its registry and verifies every selected tag.

The Images AppRole uses the [Docker writers group](../docker/README.md#image-publishers)
for the public Linux AMD64 layouts on Docker Hub.

| Bazel command                                                 | Docker Hub tag                      |
| ------------------------------------------------------------- | ----------------------------------- |
| `bazel run //infra/images/defs/base/ubuntu:publish_dockerhub` | `alwaldend/base_ubuntu:24.04`       |
| `bazel run //infra/blender/image:publish_dockerhub`           | `alwaldend/blender:5.3.1`           |
| `bazel run //infra/comfyui/image:publish_dockerhub`           | `alwaldend/infra_comfyui:0.44.0-7`  |
| `bazel run //infra/llama/image:publish_dockerhub`             | `alwaldend/infra_llama:b13578-ssh1` |

## Worker layers

Use [`oci_layer`](../../tools/oci/README.md) for worker file layers.
The ComfyUI worker uses the Zstandard default. Use Docker Engine 23 or
newer for Zstandard pulls. Blender and Llama explicitly select gzip to
preserve their released image digests. Base images and imported system
layers keep their original compression.

## Base images

Each base image directory under `defs/` owns its upstream pin and Bazel targets.

- [Fedora Cloud](defs/fedora_cloud/README.md)
- [Talos NoCloud](defs/talos_nocloud/README.md)
- [TrueNAS SCALE](defs/truenas_scale/README.md)
- Ubuntu 24.04 (Linux AMD64) is available at `//infra/images/defs/base/ubuntu:image`.
- [XCP-ng](defs/xcp_ng/README.md)

### Ubuntu packages

Ubuntu 24.04 images share one APT lock for Linux AMD64. The base image
stays unchanged when the package list grows. Each image selects the files
it needs with labels such as `@ubuntu_packages//libgl1`.

To make a new library available, add it to `defs/base/ubuntu/packages.yaml`
and run `bazel run @ubuntu_packages//:lock`. Review the versions, URLs and
SHA-256 checksums in `defs/base/ubuntu/packages.lock.json`. The resolver
uses an explicit package list. Include required transitive libraries that
the base lacks. The builder extracts files without running maintainer scripts.

## Use a base image

The [Fedora Cloud publication target](defs/fedora_cloud/README.md#publish-to-yandex-cloud)
registers the pinned disk in Compute Cloud without changing the guest filesystem.

For XCP-ng, follow the [template import instructions](../xcp_ng/README.md#template-import).
Use `//infra/xcp_ng:xo_import_template` for Fedora Cloud or
`//infra/xcp_ng:xo_import_talos_template` for Talos NoCloud.
