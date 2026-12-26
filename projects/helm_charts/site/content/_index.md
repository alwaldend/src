---
title: Helm charts
linkTitle: Helm charts
description: Shared Helm helpers, privileged namespaces and MetalLB layer 2 address pools
layout: landing
date: 2026-12-25
languages:
  - yaml
tags:
  - helm
  - k8s
# Generated from project README by //tools/repo_quality:inventory_update.
statuses:
  - active
---

The [default library](/docs/projects/helm_charts/#use-the-library)
generates release-specific names, service account names and stable
selector labels. It creates no resources on its own.

The [privileged namespace chart](/docs/projects/helm_charts/#privileged-namespace)
prepares a dedicated workload namespace and retains it on uninstall.

The [MetalLB layer 2 chart](/docs/projects/helm_charts/#metallb-layer-2)
creates an address pool and advertises it on the LAN. Only Services in
the selected namespaces can request addresses from that pool.
