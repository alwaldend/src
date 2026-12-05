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
