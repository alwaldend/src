---
title: Kubernetes Desktop
linkTitle: Kubernetes Desktop
description: A GNOME desktop on a single-node Kubernetes cluster in QEMU
layout: landing
date: 2026-12-29
tags:
  - k8s
# Generated from project README by //tools/repo_quality:inventory_update.
statuses:
  - maintenance
---

Kubernetes Desktop explores how a terminal and a text editor could run in
separate containers and appear side by side on one desktop. The aim is
to let you keep working and change the desktop configuration even if
your internet connection drops.

You can [build a reusable Talos disk and boot it in QEMU](/docs/projects/kubernetes_desktop/).
A connected launch bootstraps a disposable Kubernetes cluster and deploys
GNOME to the virtual monitor. You can rebuild and redeploy GNOME while
the cluster runs. A changed image starts a fresh desktop session.
Separate application pods are planned.
