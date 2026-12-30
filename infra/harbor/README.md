---
title: Harbor
date: 2026-06-26
description: Single-node Talos infrastructure for a private Harbor registry
tags:
  - flux
  - harbor
  - talos
---

This project defines Harbor's [Vault AppRoles](approle/README.md),
[DC1 DNS](dns/README.md) and [Talos cluster setup](tf_setup/README.md).
Each Terraform root has independent state.

The [single-node Talos module](../../projects/tf_modules/talos_cluster_xcpng/README.md#single-node-cluster)
provisions one XCP-ng VM. The control plane also schedules workloads.
Node maintenance will interrupt registry access.

## Planned registry deployment

The [central Flux cluster](../flux/README.md#git-sync) will reconcile the
[first-party overlay](../../projects/kustomization/README.md) through a
remote Flux `Kustomization` targeting `https://api.harbor.alwaldend.com:6443`.

The [cluster setup](tf_setup/README.md#flux-access) grants the Harbor
deployer `cluster-admin` on this dedicated cluster. Only trusted platform
releases should use that identity. The Harbor namespace, registry release
and persistent storage are still pending. Clients will use
`https://harbor.alwaldend.com`.
