---
title: Ingress provisioning
description: Yandex Cloud and XCP-ng provisioning for Traefik
---

The `yc` module owns the Yandex Cloud hosts and their RouterOS WireGuard
connection. It reads WireGuard peer addresses from the `ingress` group of the
shared Ansible inventory. The `xcp_ng` module owns the DC1 Fedora guest in the
`src_infra_ingress` Xen Orchestra resource set. Its address comes from the
[DC1 DNS record](../dns/dnsconfig.json).

The setup root uses the existing public ingress `tf_backend/tf` state.
The `moved` declarations transfer existing public resource addresses into
`module.yc`. Review the first `tf_setup.plan` for those moves and the LAN
guest addition. Retire jobs that invoke the prior public root before applying.
If a branch revision already provisioned the DC1 guest in `tf_backend/lan`,
reconcile that guest's state into this root before applying.
See the [LAN rollout order](../README.md#dc1-lan-ingress).

## Flux pod routing

Router1 routes each Flux pod subnet through its node's LAN address. The
[allocation map](../ansible/files/flux-pods.json) records Kubernetes
`Node.spec.podCIDR` values. Check them against the live nodes before applying
and after node replacement. The node addresses come from Flux DNS.

DC1 uses its existing default gateway. Router1 masquerades only the DC1
gateway's TCP 9080 connections to these subnets so the same-LAN return
path crosses connection tracking. Public ingress uses WireGuard. Its
Router1 peer includes the same pod ranges in `AllowedIPs`.

The forward chain jumps to a dedicated chain before `accept forward LAN`.
Only the DC1 and public gateway addresses on their respective interfaces can
reach TCP 9080. This permits that port on **any pod** in the routed ranges.
Router1 cannot filter traffic sent directly to a node on the same LAN.
Enforce workload isolation inside the cluster. When enabling NetworkPolicy
enforcement, account for the translated DC1 source and the public WireGuard
address in the Operator web policy, which currently selects pod sources.

### Rollout

1. Review `//infra/ingress/tf_setup:tf_setup.plan`. Confirm node assignments
   and firewall order. Apply the setup root before changing WireGuard.
2. Check both jump rules precede the LAN accept, and both gateway accepts
   precede the dedicated drop. RouterOS placement is creation-only.
3. Deploy the WireGuard role on the public ingress group. Check routes to
   the current Operator EndpointSlice from both gateways. Verify TCP 9080
   succeeds from each gateway and fails through Router1 from a non-gateway.
4. Keep the existing HTTPS NodePort routes until discovery, policy and
   backend transport are verified. For rollback, remove the public peer's
   pod ranges and withdraw the routes before removing the guards.
