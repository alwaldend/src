---
title: Ingress provisioning
description: Public Traefik provisioning and WireGuard routing
---

The `yc` module owns the Yandex Cloud hosts and their RouterOS WireGuard
connection. It reads WireGuard peer addresses from the `ingress` group of the
shared Ansible inventory. The existing `tf_backend/tf` state retains the
public resources under `module.yc`.

## Flux pod routing

Public Traefik reaches the Flux cluster's MetalLB address on TCP 443
over the existing WireGuard LAN route. This path requires no pod routes.
Leave direct pod routing unapplied until discovery, network policy and
backend encryption are ready.

The prepared Router1 route uses the control plane's LAN address from
Flux DNS. Check the [allocation map](../ansible/files/flux-pods.json)
against Kubernetes `Node.spec.podCIDR` before applying and after node
replacement.

The peer configuration includes the pod subnet in `AllowedIPs`. The firewall
rules jump to a dedicated chain before `accept forward LAN`. Only the public
gateway's WireGuard address may reach TCP 9080. That exception covers every
pod in the routed subnet. Router1 cannot filter traffic sent directly to a node
on the same LAN. Enforce workload isolation inside the cluster.

Verify firewall order before enabling the route. Withdraw it before
removing its firewall guard.
