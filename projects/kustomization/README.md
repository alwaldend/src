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
Vault-backed secrets and offline checks. The [Flux platform sync](../../infra/flux/README.md#git-sync)
registers each remote deployment and chooses its target.

The existing Flux, Traefik and cert-manager examples are incomplete.
Their Helm releases and source filters predate this workflow.

## Links

- Docs: https://fluxcd.io/flux/components/kustomize/kustomizations/
