---
title: Kubernetes Desktop
linkTitle: Kubernetes Desktop
description: A planned desktop for running Linux applications in Kubernetes pods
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
A connected launch bootstraps a disposable Kubernetes cluster and applies
the development Kustomization. You can redeploy to the same guest while
it runs. The graphical desktop is still planned.
