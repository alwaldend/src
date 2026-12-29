## Context

The cached Talos disk boots a new NoCloud node on every run. The
development stack needs a reachable Kubernetes API and disposable access.

## Goals / Non-Goals

Support local development and reapplication of manifests. Leave offline
bootstrap, persistent storage, GitOps and the graphical session for later.

## Decisions

Generate one machine configuration and matching client credentials. Only
the machine configuration goes on the seed. Bind both forwards to loopback
and keep the Kubernetes endpoint inside the VM on its DHCP lease.

The launcher owns the lifetime of the guest and its workspace-local
private session. The deploy target reuses its connection and the pinned
kubectl client. Keep all development resources in `kustomize/dev`.

## Risks / Trade-offs

A connected start needs working DNS, clocks and image registries.
Bound readiness waits and cancel them on shutdown. Fail if another
session owns the workspace. Keep isolated OS checks available.
