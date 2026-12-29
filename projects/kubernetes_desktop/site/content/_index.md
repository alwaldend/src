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

[Boot Kubernetes Desktop in QEMU](/docs/projects/kubernetes_desktop/)
to try a GNOME desktop on a disposable, single-node Talos cluster. The
default profile uses KVM. Open Firefox from Activities or GNOME Settings
to start a separate pod on the same display. The browser keeps its
profile until you stop the VM.

You can update the application catalog without restarting GNOME. A
browser image change takes effect on the next launch. Replacing the
GNOME image starts a fresh desktop session. Use this prototype only in
the test VM. The pods share a kernel, and startup needs internet access.
