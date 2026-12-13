---
title: MikroTik Vault AppRole
---

This project owns `src_infra_mikrotik`, its Vault identity, DNS policy and
permission to publish per-AppRole RouterOS credentials. The administrative
Vault identity manages this root through the independent
`tf_backend/approles/src_infra_mikrotik` backend.

[Core Vault](../../vault/tf/) owns the shared mounts, lookup policies and
[API writer membership](../../vault/tf/approles_dns.tf). It resolves the
MikroTik entity by name for shared memberships. The [accounts root](../accounts/)
uses group lookup to find the writer group and entity lookup to resolve its
members. It uses the separate credential policy to publish RouterOS logins.

On a new installation, provision the shared prerequisites first, then review
`bazel run //infra/mikrotik/approle:tf.plan` and the interactive `:tf.apply`
before reconciling shared memberships. For an existing installation, transfer
the AppRole bindings before applying either root. Never recreate the identity
to change Terraform ownership.
