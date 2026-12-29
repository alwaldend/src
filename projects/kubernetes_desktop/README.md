---
title: Kubernetes Desktop
description: Planned Linux desktop with graphical apps running in Kubernetes pods
statuses:
  - maintenance
tags:
  - k8s
---

Kubernetes Desktop builds a reusable Talos Linux disk and boots it in
QEMU. Each launch supplies the desktop settings and fresh credentials
through a private NoCloud seed. The guest starts the Talos API. Kubernetes
bootstrap and the graphical desktop are still planned.

## Build the disk

Use a Linux x86-64 host with the [Talos build prerequisites](../../tools/talos/README.md#execution-requirements).

```sh
bazel build //projects/kubernetes_desktop/talos:disk
```

Bazel caches the compressed NoCloud image at
`bazel-bin/projects/kubernetes_desktop/talos/disk.raw.xz`. The disk
contains no project settings or cluster credentials. You can change the
guest configuration without rebuilding the image.

## Boot in QEMU

The launcher needs `xz`, `qemu-system-x86_64` and a combined x86-64 OVMF
firmware image. It builds the disk if needed, expands a sparse writable
copy to the configured size and attaches a read-only NoCloud seed. It removes
the copy and seed when QEMU exits. Each run starts a new node.

```sh
bazel run //projects/kubernetes_desktop:qemu
```

QEMU opens a window when a display server is available. For a serial-only
session, append `-- --headless`. To override the default firmware at
`/usr/share/edk2/ovmf/OVMF.stateless.fd`, append
`-- --firmware /absolute/path/to/OVMF.fd`.

Look for `desktop-qemu` on the dashboard. The serial console reports
`machine config loaded successfully` from `nocloud`, followed
by a successful `apid` health check. Press Ctrl+A, then `x` to quit.

## Virtual machine settings

Edit `projects/kubernetes_desktop/qemu/config.yaml` and relaunch. The
defaults are two emulated CPUs, 4096 MiB of RAM and a 32 GiB disk.

- Set `cpus`, `memoryMiB` and `diskGiB` to positive integers. The expanded
  disk must fit the base image.
- Use `acceleration: tcg` for emulation or `kvm` on a host with KVM access.
  Choose `virtio-vga` or `virtio-gpu-pci` for `gpu`.
- Set `network.dhcpStart` to the guest IPv4 address on QEMU's user network.
  The launcher uses this address for the first lease and the Kubernetes
  API endpoint.
- Keep `network.isolated: true` for a disconnected guest. Setting it to
  `false` enables outbound networking. The launcher requires an explicit
  choice.

With isolation enabled, external DNS, time synchronization and image
pulls can fail. The node stays unready until the cluster is bootstrapped.

## Talos configuration

Edit these files under `projects/kubernetes_desktop/talos/` and run the
QEMU target again to use the new settings.

| File                      | Purpose                                                                         |
| ------------------------- | ------------------------------------------------------------------------------- |
| `config.yaml`             | Set the cluster name, API port, system disk, discovery, network and patch order |
| `desktop.yaml`            | Set the hostname and tag graphics and input devices for a desktop session       |
| `controlplane.patch.yaml` | Remove the default scheduling taint so workloads can run on the only node       |

The `patches` list in `talos/config.yaml` determines application order. To
add a patch, place a public `.yaml` file beside it and add its filename
to the list. At launch, `internal/talos` uses the pinned `talosctl` to
generate a fresh control plane with those patches. It writes the resulting
configuration, instance metadata and network settings to the private seed
directory. QEMU attaches the seed as a read-only drive. The credentials
stay outside the build cache.

## Test the image

```sh
bazel test //projects/kubernetes_desktop/internal/talos:talos_test
bazel test //projects/kubernetes_desktop/cmd/qemu:qemu_test
```

The seed test checks credential freshness, file permissions and machine
settings. The boot test saves selected milestones in `console.log` in its
Bazel test outputs. For a different firmware path, pass
`--test_arg=--firmware=/absolute/path/to/OVMF.fd`.

## Desktop plan

The planned single-node Kubernetes cluster will run Linux applications in
separate pods. A Wayland compositor would display their windows on the
virtual monitor and route keyboard and mouse input to them. The pods
would share the guest kernel. Per-application VMs are future work.

The goal is to manage the desktop from its own terminal. A user would
commit configuration changes to a Git repository inside the guest, and
Flux would apply them to the local cluster.

## Offline operation

Startup may require internet access. Once the desktop is running, disconnect
the guest from the internet while keeping the cluster network available.
The user should still be able to restart an app whose image is cached, edit
and save a local file, and apply or revert a desktop configuration change
using only local resources.
