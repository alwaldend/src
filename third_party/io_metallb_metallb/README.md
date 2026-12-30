---
title: MetalLB
description: Native MetalLB manifests and the legacy Helm mirror
---

## Native manifests

The [local base](kustomization.yaml) contains the unchanged
[native installation](https://metallb.io/installation/#installation-by-manifest)
from the [MetalLB release](https://github.com/metallb/metallb/releases/tag/v0.16.2).
The [Bazel fragment](include.MODULE.bazel) pins the manifest and Apache
license to the same tag. When upgrading, compare both files with the tagged
source archive and update their SHA-256 integrity values.

```sh
bazel run //third_party/io_metallb_metallb:update
bazel test //third_party/io_metallb_metallb:update_tests //infra/flux/sync:metallb_test
bazel run //tools/kubectl -- kustomize "$PWD/third_party/io_metallb_metallb"
```

Update the [image inventory](../../infra/images/defs/metallb/images.json)
and [Forgejo overlay](../../projects/kustomization/metallb/kustomization.yaml)
together. The cluster supplies its own address pools and advertisements.

## Legacy Helm mirror

The `pull` and `push` targets mirror the [upstream MetalLB chart](https://metallb.io/installation/)
to the Forgejo Helm repository. [Images](../../infra/images/README.md#oci-images)
publishes the matching controller and speaker images.

### Stage and publish

```sh
bazel run //third_party/io_metallb_metallb:pull
bazel run //third_party/io_metallb_metallb:push
bazel run //infra/images/defs/metallb:publish
```

The first command verifies the chart archive against `artifacts.json`.
The other two publish the chart and image indexes separately. Check the
`controller` and `speaker` tag destinations before publishing.

### Layer 2 values

The mirror preserves the upstream archive. Supply [values.yaml](values.yaml)
when installing the chart to use Forgejo and disable both FRR modes.
Without these overrides the chart pulls public images and enables FRR-K8s.
The image tags default to the chart's application version. On upgrade,
check the rendered images against
`infra/images/defs/metallb/images.json`.

```sh
version="$(jq -r '.charts[0].version' third_party/io_metallb_metallb/artifacts.json)"
bazel run //tools/helm -- template metallb \
  "$PWD/out/artifact-mirror/charts/metallb-$version.tgz" \
  --namespace metallb-system \
  --values "$PWD/third_party/io_metallb_metallb/values.yaml"
```

The cluster owner supplies a privileged `metallb-system` namespace and
creates the IPAddressPool and L2Advertisement after MetalLB is ready.
