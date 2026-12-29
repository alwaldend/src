---
title: Kubernetes Desktop
description: Planned Linux desktop with graphical apps running in Kubernetes pods
statuses:
  - maintenance
tags:
  - k8s
---

Kubernetes Desktop boots a disposable single-node Talos cluster in QEMU.
The launcher bootstraps Kubernetes and applies the development manifests
from `kustomize/dev`. The first resource is the `kubernetes-desktop`
namespace. The graphical desktop and applications are still planned.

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
copy to the configured size and attaches a read-only NoCloud seed. Allow
outbound access for DNS, time synchronization and container image pulls.
A first boot under software emulation can take several minutes.

```sh
bazel run //projects/kubernetes_desktop:qemu
```

QEMU opens a window when a display server is available. For a serial-only
session, append `-- --headless`. To override the default firmware at
`/usr/share/edk2/ovmf/OVMF.stateless.fd`, append
`-- --firmware /absolute/path/to/OVMF.fd`.

The launcher uses the authenticated Talos API to wait for etcd to enter
`Preparing`, bootstraps it once and retrieves a private kubeconfig.
Once the node is Ready, it runs
`kubectl apply -k` with the development manifests. Wait for
`Desktop cluster ready`. Use `-- --timeout=20m` to change the default
15-minute startup deadline. Press Ctrl+A, then `x` to quit.

For an isolated Talos boot without bootstrap, port forwarding or
deployment, append `-- --isolated`.

## Deploy changes to the running guest

Keep the launcher running. Put `.yaml` or `.yml` resources under
`projects/kubernetes_desktop/kustomize/dev/` and list them in
`kustomization.yaml`. From a second terminal in the same checkout, run

```sh
bazel run //projects/kubernetes_desktop:deploy
```

This reapplies the development Kustomization to the current guest. The
target fails if no connected session has completed its first deployment.
It never uses your default Kubernetes context. Apply leaves resources in
place if you remove them from the Kustomization. To check a manifest
error without contacting the cluster, render the directory locally.

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kubernetes_desktop/kustomize/dev"
```

One connected guest can run per checkout. Its disk, seed and client
credentials live in a unique directory under the private, ignored
`out/kubernetes-desktop/`. The launcher removes the session on exit.
Each launch starts a new cluster. A pending deploy cannot switch to a
replacement guest. Restart to pick up VM or Talos configuration
changes. If the launcher was forcibly killed, confirm that its guest
has stopped before removing a leftover session directory.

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
- Set `network.isolated: true` to make isolated Talos boots the default.
  The checked-in profile enables outbound networking.
- The connected launcher forwards the Talos and Kubernetes APIs only on
  host loopback. Change `network.talosHostPort` and `network.kubeHostPort`
  to choose two free ports. The guest Kubernetes API listens on the
  `apiPort` in the Talos profile.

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
directory. QEMU attaches the seed as a read-only drive. The matching Talos
client credentials and kubeconfig stay on the host outside the seed.
No credentials enter the build cache.

## Test the image

```sh
bazel test //projects/kubernetes_desktop/internal/talos:talos_test
bazel test //projects/kubernetes_desktop/cmd/qemu:qemu_test
```

The seed test checks credential freshness, file permissions and machine
settings. The isolated boot test saves selected milestones in `console.log`
in its Bazel test outputs. For a different firmware path, pass
`--test_arg=--firmware=/absolute/path/to/OVMF.fd`.

To check the Kustomization offline, run the deployment library test. To
test the full connected launch, stop any guest using the configured ports
and allow outbound image pulls. The connected test applies the development
resources twice and records the result in `deployment.log`.

```sh
bazel test //projects/kubernetes_desktop/internal/deploy:deploy_test
bazel test //projects/kubernetes_desktop/cmd/qemu:connected_test
```

## Desktop plan

The planned single-node Kubernetes cluster will run Linux applications in
separate pods. A Wayland compositor would display their windows on the
virtual monitor and route keyboard and mouse input to them. The pods
would share the guest kernel. Per-application VMs are future work.

The goal is to manage the desktop from its own terminal. A user would
commit configuration changes to a Git repository inside the guest, and
Flux would apply them to the local cluster.

## Offline operation

The connected launch downloads Kubernetes images. The longer-term goal is
to run cached applications and apply local changes after disconnecting.
The current isolated mode stops at the Talos API.
