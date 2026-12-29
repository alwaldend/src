## Context

The trusted GNOME pod owns the seat in a disposable, single-node guest.
Applications need only the compositor socket to show a window.

## Goals / Non-Goals

Support live catalog updates and Settings, keep browser packages independent,
reuse Firefox's profile inside the VM and avoid an idle browser. Storage
across VM launches, desktop portals and VM isolation are outside this prototype.

## Decisions

- Keep KVM in the checked-in profile. The existing TCG option works without KVM.
- Use labeled PodTemplates as the catalog. GNOME reads generated desktop files.
  The Kubernetes API admits one Job per app name, even for simultaneous
  activations. On conflict, reuse a running app or a pending launch with
  the same template digest. Wait for finished Jobs to disappear before
  relaunching. Cancel superseded pending Jobs with foreground deletion
  and a resource version precondition. Closing the last window ends the
  Job without restarting the browser.
- Store Firefox's profile on the guest's Talos directory volume. Assign
  ownership once per pod, without giving the browser root access.
- Publish the Wayland socket in a dedicated guest directory mounted read-only
  by the browser. Probe the listener to reject stale socket files. Pin both
  images by digest in the live overlay and reject duplicate repositories.

## Risks / Trade-offs

Creating Jobs in a privileged namespace conveys guest administrator power.
Trust the catalog and GNOME only in this test VM. Disable token mounting in
the browser. The shared kernel and compositor offer limited isolation.
Settings uses GNOME's built-in views and cannot manage Kubernetes permissions.
