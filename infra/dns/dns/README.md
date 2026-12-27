---
title: Domain verification
description: GlobalSign verification in the global and DC1 DNS views
tags:
  - terraform
---

This root manages GlobalSign verification from `dnsconfig.json` in both
views. [Email](../../email/dns/) manages mail records separately.
Complete the [mail state transfer](../README.md#transfer-mail-to-email)
before running ordinary plans or applies against the split configuration.

The `//infra/dns/dns:tf.<operation>` targets use the `src_infra_dns` AppRole and its
existing Vault-backed HTTP state. Both Cloudflare and RouterOS credentials
are injected through the `tf=1` stage label.

Keep `dns_enabled` at its default of `true` to retain the adopted records.
Reconciliation against the adopted state and unchanged declarations must
propose no record changes.

The root's `dns_import_addresses` output gives addresses relative to
`module.dns`. See [DNS migration and recovery](../README.md#migration-and-recovery)
for the adoption procedure and provider ID requirements.

Run `bazel test //infra/dns/dns:all //infra/dns:config_test` for offline
validation with mocked providers. Plans, imports and applies require separate
authorization.
