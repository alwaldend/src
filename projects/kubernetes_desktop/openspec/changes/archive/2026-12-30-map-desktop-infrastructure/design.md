## Context

The host starts QEMU and applies manifests. A long-running GNOME pod
provides the desktop and an on-demand Firefox pod runs the browser.

## Goals / Non-Goals

Explain where the components run and how they communicate. Keep the
command walkthrough in the README.

## Decisions

Group components by VM and pod. Label the Kubernetes resources, the
Wayland socket, the virtual devices and the guest profile separately.

## Risks / Trade-offs

Nested groups can make labels difficult to read. Inspect both theme
renders and check each connection against the implementation.
