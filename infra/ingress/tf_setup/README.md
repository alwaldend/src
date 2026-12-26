---
title: Ingress provisioning
description: Public Traefik provisioning and WireGuard routing
---

The `yc` module owns the Yandex Cloud hosts and their RouterOS WireGuard
connection. It reads WireGuard peer addresses from the `ingress` group of the
shared Ansible inventory. The existing `tf_backend/tf` state retains the
public resources under `module.yc`.

## Flux pod routing

The dedicated Flux cluster has been retired. Leave the pod routes unapplied
until a new deployment has verified its addresses, policies and encryption.

The configured Router1 routes send each Flux pod subnet through its node's
LAN address. The [allocation map](../ansible/files/flux-pods.json) records
Kubernetes `Node.spec.podCIDR` values. Check them against the live nodes
before applying and after node replacement. The node addresses come from
Flux DNS.

The peer configuration includes the pod ranges in `AllowedIPs`. The firewall
rules jump to a dedicated chain before `accept forward LAN`. Only the public
gateway's WireGuard address may reach TCP 9080. That exception covers every
pod in the routed ranges. Router1 cannot filter traffic sent directly to a node
on the same LAN. Enforce workload isolation inside the cluster.

Before enabling these routes, verify current node assignments, firewall
order and backend encryption. Keep the existing HTTPS NodePort until
discovery and network policy are ready. Withdraw routes before removing
their firewall guards.
