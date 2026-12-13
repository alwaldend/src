---
title: alwaldend.com DNS
description: Owner-local DNS Terraform
---

This root manages the records in [dnsconfig.json](dnsconfig.json) using
`//projects/alwaldend.com/dns:tf.<operation>`. Follow the
[shared transfer procedure](../../../infra/dns/README.md#transfer-from-service-state)
before operating this root.

This root owns the public apex alias, DC1 apex addresses, both views of
`www` and `www-staging`, and the public staging delegation.
[Shared DNS](../../../infra/dns/dns/) retains mail and verification records.
The [Yandex root](../tf_yandex/) tracks the staging VM address.

DC1 uses the website's [API writer login](../../../infra/mikrotik/accounts/README.md).
Its RouterOS write permissions extend beyond website DNS.
