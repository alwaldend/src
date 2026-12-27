---
title: alwaldend.com DNS
description: Owner-local DNS Terraform
---

This root manages the records in [dnsconfig.json](dnsconfig.json) using
`//projects/alwaldend.com/dns:tf.<operation>`. Follow the
[shared transfer procedure](../../../infra/dns/README.md#transfer-from-service-state)
before operating this root.

This root owns the public apex and `www` aliases, both views of `www-staging` and both public delegations. DC1 clients follow the public website records.
[Email](../../../infra/email/) owns mail records and
[DNS](../../../infra/dns/dns/) owns GlobalSign verification.
The [Yandex root](../tf_yandex/) tracks both VM addresses.

The local staging record uses the website's [API writer login](../../../infra/mikrotik/accounts/README.md).
Its RouterOS write permissions extend beyond website DNS.

The flattened apex alias targets `yc.static-site.alwaldend.com`.
The previous `host1.yc.website.alwaldend.com` origin is retained.
Verify it serves valid HTTPS and the intended content before any rollback. The two website delegations let the Yandex root
publish each VM address independently. Keep the existing `download_global`
Terraform key when updating the production alias to preserve the record ID.
