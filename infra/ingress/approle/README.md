---
title: Ingress Vault AppRole
---

This root owns `src_infra_ingress`, its DNS access policy, SSH host signing
role, and DC1 ACME enrollment. The central Vault root still owns the shared
mounts and the `approles` and `ansible` groups. It looks up the ingress
entity and group by their existing names so their membership keeps the same IDs.

## State ownership

The [deployment record](../openspec/changes/archive/2026-12-26-add-lan-ingress/deployment.md)
records adoption of the existing Vault resources. Review future changes with
`bazel run //infra/ingress/approle:tf.plan`.
