---
title: Kubernetes Desktop
description: A GNOME desktop running in a Kubernetes pod on Talos in QEMU
statuses:
  - maintenance
tags:
  - k8s
---

Kubernetes Desktop boots a disposable single-node Talos cluster in QEMU.
The launcher bootstraps Kubernetes and applies `kustomize/dev`. One
GNOME pod uses the guest's virtual monitor, keyboard and mouse. The image
includes GNOME Settings. Firefox runs in its own pod when launched.

Run this prototype only in the test VM. The privileged desktop pod can
control the guest. It signs in automatically and screen locking is
disabled. Keep untrusted workloads out of its namespace.

Deploying Firefox adds a launcher to GNOME. The browser pod starts
when you open the launcher. Closing the window removes the pod and
leaves the launcher and guest profile in place.

[![Host tools apply a GNOME Deployment and Firefox PodTemplate to the Talos VM. In the GNOME pod, the catalog sidecar writes the launcher and GNOME Shell invokes a helper that creates a Firefox Job. The browser pod stores its profile on the guest disk and communicates with GNOME over a Wayland socket. GNOME uses the virtual GPU and input devices to interact with the QEMU window.](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## Firefox walkthrough

The 50-second demo shows Firefox appearing in GNOME, opening example.com
and exiting while its launcher stays installed. QEMU and both terminals
come from one session. The edit skips waits and plays the footage at
1.25× speed with an excerpt from _Dreadnought_.

To rebuild it without starting a VM, use the
[HyperFrames prerequisites](../../tools/hyperframes/README.md#build-a-video)
and repository bucket access.

```sh
bazel build //projects/kubernetes_desktop/site/video:render
bazel test //projects/kubernetes_desktop/site/video:render_test
```

Open `bazel-bin/projects/kubernetes_desktop/site/video/kubernetes-desktop.webm`.
The test compares decoded frames with all three recordings and checks the
soundtrack across the full edit.

## Build the disk

Use a Linux x86-64 host with the [Talos build prerequisites](../../tools/talos/README.md#execution-requirements).

```sh
bazel build //projects/kubernetes_desktop/talos:disk
```

Bazel caches the compressed NoCloud image at
`bazel-bin/projects/kubernetes_desktop/talos/disk.raw.xz`. The disk
contains no project settings or cluster credentials. You can change the
guest configuration without rebuilding the image.

## Build the desktop images

Build either single-platform OCI layout directly with Bazel.

```sh
bazel build //projects/kubernetes_desktop/gnome:image
bazel build //projects/kubernetes_desktop/firefox:image
bazel test //projects/kubernetes_desktop/images:layout_test
```

The layouts under `bazel-bin/projects/kubernetes_desktop/{gnome,firefox}/image`
share the `images:runtime` base. Bazel downloads the pinned Ubuntu 24.04
image and package archives, then assembles the layers in the sandbox.
No container engine or registry login is required.

The runtime supplies the common libraries, fonts, Mesa and CA certificates.
GNOME adds its desktop packages, session configuration and application
launcher. A systemd unit prepares the desktop account and caches before
GDM signs in the user. Firefox adds [Mozilla's pinned browser](../../third_party/org_mozilla_firefox/README.md)
and prepares GTK caches in a private runtime directory as UID 1000.
The two apps share a Wayland display with software rendering.

### Prepare the Talos cache

```sh
bazel build //projects/kubernetes_desktop/images:cache
```

Both `:qemu` and `:deploy` build this cache automatically. The cache adapter
reads image names from `kustomize/dev`, stores the original manifests and
deduplicates blobs under `bazel-bin/projects/kubernetes_desktop/images/cache`.
Use a distinct repository name for each image because Kustomize matches
images across tags. The guest pulls the images from a loopback-only server
that reads a private copy of the cache for this QEMU session.
Kubernetes control plane images still come from their upstream registries.

### Update the package selection

The image targets select archives from the [shared Ubuntu lock](../../infra/images/README.md#ubuntu-packages)
and a dated desktop archive. To add or refresh desktop packages, edit
`images/packages.yaml`, including required dependencies, then run

```sh
bazel run @desktop_packages//:lock
```

Review the versions, URLs and checksums in `images/packages.lock.json`.
Select the resulting labels in the shared runtime or in the relevant
application's layer. Package extraction skips installation scripts.
Check any required service links, accounts and generated caches, then
run the connected guest test.

## Boot in QEMU

The launcher needs access to `/dev/kvm`, `xz`, `qemu-system-x86_64` and a
combined x86-64 OVMF firmware image. It builds the disk and images,
expands a sparse writable copy to the configured size and attaches a
read-only NoCloud seed. Allow
outbound access for DNS, time synchronization and container image pulls.
Without KVM access, set `acceleration: tcg` in `qemu/config.yaml` first.
Allow about 15 minutes for a first boot under software emulation.

```sh
bazel run //projects/kubernetes_desktop:qemu
```

QEMU opens a window when a display server is available. For a serial-only
session, append `-- --headless`. To override the default firmware at
`/usr/share/edk2/ovmf/OVMF.stateless.fd`, append
`-- --firmware /absolute/path/to/OVMF.fd`.

The launcher uses the authenticated Talos API to wait for etcd to enter
`Preparing`, bootstraps it once and retrieves a private kubeconfig.
Once the node is Ready, it renders the development Kustomization, applies
the result and waits for the desktop user's Wayland socket to accept connections.
After `Desktop cluster ready`, GNOME Shell can take another minute or two
to draw the desktop under emulation. Use
`-- --timeout=30m` to change the default 20-minute startup deadline.
Press Ctrl+A, then `x` in the launching terminal to quit.

For an isolated Talos boot without bootstrap, port forwarding or
deployment, append `-- --isolated`.

## Install Firefox in a running desktop

The default boot includes the Firefox launcher. To start with GNOME and
an empty application catalog, run this instead.

```sh
bazel run //projects/kubernetes_desktop:qemu -- --no-apps
```

Wait for `Desktop cluster ready`. In a second terminal in the same checkout,
list the installed applications and running pods, then apply the full
development configuration.

```sh
bazel run //projects/kubernetes_desktop:kubectl -- get podtemplates,pods -o name
bazel run //projects/kubernetes_desktop:deploy
bazel run //projects/kubernetes_desktop:kubectl -- get podtemplates,pods -o name
```

The first list shows only the GNOME pod. After deployment, look for
`podtemplate/firefox` and search for Firefox in Activities. Open the
browser and repeat the last command. A Firefox pod appears while the
window is open. Close it and check again after a few seconds. The
template stays installed so you can reopen Firefox.

The project’s `kubectl` target uses the pinned client, private credentials
and forwarded API port of the running guest. It defaults to the desktop
namespace. It fails if the guest is missing or still starting.

## Open an application

Search for Firefox in Activities or use **Settings → Apps → Firefox → Open**.
The catalog sidecar polls the namespace every five seconds for PodTemplates
labeled `desktop.alwaldend.com/application=true`. Each template needs a
DNS label as its name, a `Never` restart policy and the display name and
icon annotations shown in `kustomize/dev/firefox.yaml`.
The sidecar writes desktop entries into a shared volume. GNOME runs
`catalog launch <name>` on activation.

The helper creates one Kubernetes Job per app. Rapid clicks reuse the
same Job, even while the browser is starting. Closing Firefox lets
Kubernetes remove its Job and pod. If the Job still looks active on
relaunch, the helper rechecks it for two seconds and then checks its
pod's container status. When it sees an exit it waits for cleanup and
retries. If both status reports still show a running browser after the
recheck, another click may be necessary.
A template update takes effect when you next open the app. If an older
version is still waiting to start, the helper checks its containers before
cancelling it. A running browser keeps its session through the update.

Firefox uses the same profile across launches and pod replacements.
Talos provides a directory on the guest disk at `/var/mnt/firefox`. A short
init container makes the directory private and assigns it to UID 1000.
Its only Linux capability is `CHOWN`. The browser mounts the directory
at `/profile`. **Exiting QEMU erases the profile** along with the rest
of the guest disk.

GNOME Settings sees a regular desktop entry and displays “App is not
sandboxed”. It cannot inspect or change Kubernetes permissions.

GNOME creates a Unix socket under `/run/desktop-wayland`. Both pods mount
the same guest directory on this single node. Firefox connects through
`WAYLAND_DISPLAY` as UID 1000 with a read-only mount. It receives no
Kubernetes credentials, session bus, GPU or input devices.

Treat GNOME and the templates as trusted. The desktop service account can
list PodTemplates and pods, and get, create and delete Jobs in the
privileged desktop namespace. Those rights allow control of the guest.
The browser shares the guest kernel and compositor.
Talos restricts user namespaces, which can reduce Firefox sandbox protection.
Use the prototype for testing and keep sensitive data out of it.

## Deploy changes to the running guest

Keep the launcher running. Edit the image inputs in
`projects/kubernetes_desktop/gnome/`, `projects/kubernetes_desktop/firefox/`
or the shared `projects/kubernetes_desktop/images/` package. You can also
edit `projects/kubernetes_desktop/kustomize/dev/`. List new `.yaml` or `.yml`
resources in `kustomization.yaml`. From a second terminal
in the same checkout with the same Bazel configuration, run

```sh
bazel run //projects/kubernetes_desktop:deploy
```

At boot and on each deploy, the launcher stages the images, copies the
Kustomize overlay and verifies that the session cache has each pinned
digest. Boot uses that copy even if you rebuild during startup. If a
concurrent build leaves a pin unavailable, staging stops before apply.
Rebuilds and failed updates leave previous digests available until QEMU
exits.

A Firefox change takes effect on the next launch. Changing GNOME's image
or pod template replaces the desktop and discards its session and home
directory. Talos, Kubernetes and unrelated pods stay up.

The target requires a connected session that has finished its first
deployment. It never uses your default Kubernetes context. The launcher
watches the Deployment labeled `app.kubernetes.io/name=gnome` in the
rendered resources.
Apply leaves removed or renamed resources in place. Set the application
label to `"false"` and redeploy to retire a launcher. Start a fresh VM when
renaming the desktop so two sessions cannot compete for the display.

To check a manifest error without contacting the cluster, render the
directory locally.

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kubernetes_desktop/kustomize/dev"
```

One connected guest can run per checkout. Its disk, seed and client
credentials live in a unique directory under the private, ignored
`out/kubernetes-desktop/`. The launcher removes the session on exit.
Each launch starts a new cluster. A pending deploy cannot switch to a
replacement guest. Restart QEMU to pick up VM or Talos configuration
changes. If the launcher was forcibly killed, confirm that its guest
has stopped before removing a leftover session directory.

## Virtual machine settings

Edit `projects/kubernetes_desktop/qemu/config.yaml` and relaunch. The
defaults are KVM, two virtual CPUs, 4096 MiB of RAM and a 32 GiB disk.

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
| `desktop.yaml`            | Set the hostname, tag desktop devices and allocate Firefox profile storage      |
| `registry.yaml`           | Map the local registry to the host loopback address through QEMU                |
| `controlplane.patch.yaml` | Remove the default scheduling taint so workloads can run on the only node       |

The `patches` list in `talos/config.yaml` determines application order. To
add a patch, place a public `.yaml` file beside it and add its filename
to the list. At launch, `internal/talos` uses the pinned `talosctl` to
generate a fresh control plane with those patches. It writes the resulting
configuration, instance metadata and network settings to the private seed
directory. QEMU attaches the seed as a read-only drive. The matching Talos
client credentials and kubeconfig stay on the host outside the seed.
No credentials enter the build cache.

During a connected launch, `talosctl image cache-serve` serves the
desktop layers on host loopback. The VM reaches this service through
QEMU's `10.0.2.2` alias. Only `desktop.invalid` uses that mirror. The
launcher reads the matching mirror from the generated Talos configuration
and stops the server on exit.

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
and allow outbound image pulls. The connected test starts with an empty
catalog, adds Firefox without replacing GNOME, launches it through
its desktop entry twice in quick succession and checks that one pod
starts. It then signals Firefox to exit and activates the launcher again
before waiting for cleanup. The replacement browser must reopen the same
database. The test records the result in `deployment.log`.

```sh
bazel test //projects/kubernetes_desktop/internal/deploy:deploy_test
bazel test //projects/kubernetes_desktop/cmd/qemu:connected_test
```

## Desktop plan

Per-application VMs are future work.

The goal is to manage the desktop from its own terminal. A user would
commit configuration changes to a Git repository inside the guest, and
Flux would apply them to the local cluster.

## Offline operation

The connected launch downloads Kubernetes images. The longer-term goal is
to run cached applications and apply local changes after disconnecting.
The current isolated mode stops at the Talos API.
