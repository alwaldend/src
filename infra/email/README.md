---
title: Email
date: 2026-12-27
description: Mail routing and sender authentication for alwaldend.com
tags:
  - dns
  - terraform
---

Email setup currently consists of [DNS records](dns/) in Cloudflare and
the DC1 router. Proton Mail handles `alwaldend.com`, SimpleLogin handles
`simplelogin.alwaldend.com`, and Yandex handles `yandex.alwaldend.com`.

The declaration in `dns/dnsconfig.json` includes MX records, domain
verification for mail providers, SPF, DKIM and DMARC.
[DNS](../dns/dns/) owns GlobalSign verification. The
[website](../../projects/alwaldend.com/dns/) owns apex routing and `www`.

The [Email AppRole](approle/) authenticates the DNS root to Vault.
Provision the role and complete the
[mail state transfer](../dns/README.md#transfer-mail-to-email) before
running ordinary DNS plans or applies.
