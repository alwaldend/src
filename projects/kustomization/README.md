---
title: Kustomization
description: Kubernetes resources for Flux, Traefik, and cert-manager
statuses:
  - maintenance
languages:
  - kustomization
tags:
  - k8s
  - flux
---

This project owns first-party Kustomize bases and overlays. Follow
[`repo-kustomize`](skills/repo-kustomize/SKILL.md) for Bazel vendoring,
Vault-backed secrets and offline checks. The [Flux cluster](../../infra/flux/README.md#git-sync)
reserves a separate path for platform sync.

## Flux Operator

The [operator overlay](flux-operator/kustomization.yaml) uses the
[vendored base](../../third_party/io_controlplane_flux_operator/README.md)
and pins the Forgejo image by digest. It retains the upstream CRDs and
`cluster-admin` binding. The bootstrap process must supply the FluxInstance
and Git sync configuration separately.

Render the overlay offline and check the upstream tag and mirror digest
against the [image inventory](../../infra/images/defs/flux_operator/images.json).

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kustomization/flux-operator"
bazel test //infra/images/defs/flux_operator:inventory_test
```

## Legacy examples

The `flux-repo`, Traefik and cert-manager examples are incomplete.
Their Helm releases and source filters predate this workflow.

## Links

- Docs: https://fluxcd.io/flux/components/kustomize/kustomizations/
