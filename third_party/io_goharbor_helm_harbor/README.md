---
title: io_goharbor_helm_harbor
description: Harbor
tags:
  - k8s
  - helm
---

The package exposes the pinned upstream archive as a Helm dependency and
as the input to the [existing publisher](../README.md#publish-vendored-helm).
The [image inventory](../../infra/images/defs/harbor/images.json) covers the
containers rendered with Trivy disabled. Run
`bazel test //infra/images/defs/harbor:inventory_test` to check the pins offline.

## Links

- Releases: https://github.com/goharbor/harbor-helm/releases

