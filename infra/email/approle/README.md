---
title: Email Vault AppRole
---

This root declares `src_infra_email` and its DNS policy. The role manages
its own state and reads the existing Cloudflare and RouterOS credential
references through the shared DNS access module. The `global_admins`
group can bootstrap the role.

The Vault administrative configuration manages the role through
`//infra/email/approle:tf.<operation>` in a separate backend. Provision
the shared Vault mounts and administrator group first. Verify the role
is deployed before starting the [mail DNS transfer](../../dns/README.md#transfer-mail-to-email).
