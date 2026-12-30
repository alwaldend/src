---
title: Flux DNS
description: Owner-local DNS Terraform
---

This root manages the records in [dnsconfig.json](dnsconfig.json) using
`//infra/flux/dns:tf.<operation>`. Follow the
[shared transfer procedure](../../dns/README.md#transfer-from-service-state)
before operating this root.

The DC1-only `ingress.flux.alwaldend.com` record reserves an address for
cluster ingress. The `operator.flux.alwaldend.com` CNAME targets it in DC1
and `ingress.alwaldend.com` globally. The [operator bootstrap](../tf/README.md)
creates an internal Service. Neither DNS route has a cluster ingress yet.
The Kubernetes API uses its own address.
