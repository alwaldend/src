## Context

The Harbor AppRole owns private DNS and a Kubernetes OIDC provider. Flux
runs on a separate Talos VM and will manage the Harbor release later.

## Goals / Non-Goals

Define the cluster and deploy DNS only. Leave VM creation, live permission
changes, remote Flux authentication and registry storage for later rollouts.

## Decisions

Use the single-node Talos module with a dedicated state path, the existing
Vault issuer and a scoped Xen Orchestra session. Derive the API firewall
from the Harbor, Flux and development inventories. Keep Flux network
reachability separate from authorization to deploy.

## Risks / Trade-offs

The only node holds etcd and all workloads. Back up etcd before replacement
and keep persistent registry data off the disposable VM disks.
