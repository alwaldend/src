## Context

The guest boots a standard Talos disk. The launcher owns the disposable
connection and applies a local Kustomization. The guest has a VirtIO GPU,
virtual terminals and PS/2 input.

## Goals / Non-Goals

Show one Wayland desktop in the QEMU window. Defer independent application
pods, offline startup, persistent home directories and other hardware.

## Decisions

Keep the GNOME system userspace in a project image built on the existing
Ubuntu base. Give the guest local access to that image. Run one desktop
with a replacement strategy that releases the devices before a new pod
starts. Reuse the Talos seat tags and verify graphics and input in QEMU.

## Risks / Trade-offs

The desktop has broad privileges in the disposable guest. Limit admission
to its own namespace and disable automatic service account credentials.
Verify systemd cgroups, the graphics seat and a visible session before
treating the pod as ready. Software rendering can be slow on TCG.
