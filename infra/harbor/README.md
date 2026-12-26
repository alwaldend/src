---
title: Harbor
date: 2026-06-26
description: Private registry planned for deployment by Flux on a single Talos node
tags:
  - flux
  - harbor
  - talos
---

This project currently defines Harbor's [Vault AppRoles](approle/README.md)
and [DC1 DNS records](dns/README.md). Cluster provisioning and the Harbor
release are still pending.

## Planned deployment

Harbor will run on its own [single-node Talos cluster](../../projects/tf_modules/talos_cluster_xcpng/README.md#single-node-cluster)
on XCP-ng. The control plane will also run the registry workloads. During
node maintenance the registry will be unavailable.

The [central Flux cluster](../flux/README.md#proposed-project-deployments-to-existing-clusters)
will reconcile Harbor through a remote `HelmRelease`. Its target will be
`https://api.harbor.alwaldend.com:6443`, with permissions scoped to the
Harbor namespace. Flux will own chart installation and upgrades. Terraform
will handle infrastructure only.

Registry clients will continue to use `https://harbor.alwaldend.com`.
