---
title: Email DNS
description: DNS declarations for Proton Mail, SimpleLogin and Yandex
---

Edit `infra/email/dns/dnsconfig.json` for mail routing, authentication and
mail provider verification in the global and DC1 views.

The `//infra/email/dns:tf.<operation>` targets use the
[`src_infra_email` AppRole](../approle/) and its own `tf_backend/dns`
state. [GlobalSign](../../dns/dns/) stays in the original DNS state.
Complete the [mail state transfer](../../dns/README.md#transfer-mail-to-email)
before ordinary plans or applies.

Run `bazel run //infra/dns:lint` to inspect ownership and
`bazel test //infra/email/... //infra/dns/dns:all //infra/dns:config_test`
to check the role and both DNS roots offline.
