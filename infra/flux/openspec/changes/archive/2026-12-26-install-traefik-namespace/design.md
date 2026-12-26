## Context

The workload release needs a dedicated namespace that permits host ports.

## Goals / Non-Goals

Reuse the shared chart across clusters without changing ingress routing.

## Decisions

Store `traefik-namespace` in `kube-system` and order `traefik` after it.
Use the ingress inventory for the target of both releases. Remove Talos
ownership and leave automatic Helm ownership takeover disabled.

## Risks / Trade-offs

An unmanaged namespace blocks a fresh install and requires deliberate
migration. Uninstall retains the privileged namespace without a workload
admission policy, so administrators must retain exclusive write access.
