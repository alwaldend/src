---
title: MetalLB
description: Pinned MetalLB Helm chart for layer 2 load balancing
---

The `pull` and `push` targets mirror the [upstream MetalLB chart](https://metallb.io/installation/)
to the Forgejo Helm repository. [Images](../../infra/images/README.md#oci-images)
publishes the matching controller and speaker images.

## Stage and publish

```sh
bazel run //third_party/io_metallb_metallb:pull
bazel run //third_party/io_metallb_metallb:push
bazel run //infra/images/defs/metallb:publish
```

The first command verifies the chart archive against `artifacts.json`.
The other two publish the chart and image indexes separately. Check the
`controller` and `speaker` tag destinations before publishing.

## Layer 2 values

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
