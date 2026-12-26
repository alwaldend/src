---
title: Harbor Vault AppRoles
---

This root owns the existing Harbor AppRoles, DNS and SSH policies, PKI signing
role, OIDC providers, and Harbor identity groups. Shared Vault owns its mounts
and cross-component memberships. The [DNS root](../dns/README.md) keeps its
separate backend and authenticates as `src_infra_harbor`.

The `src_infra_harbor` AppRole reads the [public Flux issuer record](../../../projects/tf_modules/talos_cluster_xcpng/flux.json)
for [cluster setup](../tf_setup/README.md). The grant covers only that KV
record. Flux keeps its Talos credentials in a separate record.

Review changes with `//infra/harbor/approle:tf.plan`. The
[state transfer record](../openspec/changes/archive/2026-12-26-retain-harbor-dns-and-approle/design.md#state-transfer)
documents the completed migration from shared Vault.
