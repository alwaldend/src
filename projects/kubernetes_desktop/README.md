---
title: Kubernetes Desktop
description: Planned Linux desktop with graphical apps running in Kubernetes pods
statuses:
  - maintenance
tags:
  - k8s
---

Kubernetes Desktop is a proposal for running Linux applications in separate
pods and displaying their windows on one desktop. This project currently
contains documentation only. There is no bootable image yet.

## First prototype

The first prototype would run a single-node Kubernetes cluster in QEMU,
with Talos Linux as the guest operating system. A Wayland compositor would
display application windows on the virtual monitor and route keyboard and
mouse input to them. The pods would share the guest kernel. Per-application
VMs are future work.

The goal is to manage the desktop from its own terminal. A user would
commit configuration changes to a Git repository inside the guest, and
Flux would apply them to the local cluster.

## Offline operation

Startup may require internet access. Once the desktop is running, disconnect
the guest from the internet while keeping the cluster network available.
The user should still be able to restart an app whose image is cached, edit
and save a local file, and apply or revert a desktop configuration change
using only local resources.
