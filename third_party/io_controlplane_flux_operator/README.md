---
title: io_controlplane_flux_operator
description: Flux operator
tags:
  - flux
  - flux-operator
---

## Kustomize base

The [local base](kustomization.yaml) uses the upstream [installation
manifest](install.yaml) and includes the Operator, its CRDs and a
`cluster-admin` binding for its ServiceAccount. The base creates no
`FluxInstance`. Keep the Forgejo image override and deployment settings in
the [first-party overlay](../../projects/kustomization/README.md).

The [Bazel fragment](include.MODULE.bazel) pins the manifest and its
[upstream license](LICENSE) to the same release. The CLI toolchain and
Helm chart have independent pins. To refresh the base, update
`_MANIFEST_VERSION` and both integrity values, then run from the repository root.

```sh
bazel run //third_party/io_controlplane_flux_operator:update
bazel test //third_party/io_controlplane_flux_operator:update_tests
bazel run //tools/kubectl -- kustomize "$PWD/third_party/io_controlplane_flux_operator"
```

Check `install.yaml` against the release checksums and commit both upstream
files unchanged. Match the [image inventory](../../infra/images/defs/flux_operator/images.json)
to the Deployment tag and pin the multi-platform index digest. Review the
rendered image, permissions and CRDs before use.

## Links

- Site: https://fluxoperator.dev
- Releases: https://github.com/controlplaneio-fluxcd/flux-operator/releases
