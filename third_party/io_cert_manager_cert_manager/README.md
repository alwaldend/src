---
title: cert-manager artifacts
---

## Installation manifest

The [local base](kustomization.yaml) contains the unchanged
[cert-manager v1.20.3 release manifest](https://github.com/cert-manager/cert-manager/releases/tag/v1.20.3).
The [Bazel fragment](include.MODULE.bazel) pins the manifest and Apache
license. Verify the release asset digest and the license from the matching
tag before updating both pins.

```sh
bazel run //third_party/io_cert_manager_cert_manager:update
bazel test //third_party/io_cert_manager_cert_manager:update_tests //infra/flux/sync:cert_manager_test
bazel run //tools/kubectl -- kustomize "$PWD/third_party/io_cert_manager_cert_manager"
```

Update the [image inventory](../../infra/images/defs/cert_manager/images.json)
and [reusable overlay](../../projects/kustomization/cert-manager/kustomization.yaml)
together. The release manifest omits the chart's startup API check Job.

## Legacy Helm mirror

The mirror stages and publishes the cert-manager Helm chart.
[Images](../../infra/images/README.md#oci-images) publishes the controller,
webhook, CA injector, ACME HTTP-01 solver and startup API check images.
