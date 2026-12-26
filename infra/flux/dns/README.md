---
title: Flux DNS
description: Owner-local DNS Terraform
---

This root manages the records in [dnsconfig.json](dnsconfig.json) using
`//infra/flux/dns:tf.<operation>`. Follow the
[shared transfer procedure](../../dns/README.md#transfer-from-service-state)
before operating this root.

The DC1-only `ingress.flux.alwaldend.com` record supplies the MetalLB
address to the [workload root](../tf/README.md#metallb-and-traefik) and
the public gateway. Verify that this address is unused on the LAN before
deployment.

The `operator.flux.alwaldend.com` CNAME targets `ingress.flux.alwaldend.com`
in DC1 and `ingress.alwaldend.com` globally. A fresh cluster needs the API
record before setup, so its Operator alias exists before the UI is ready.
For an upgrade with working API DNS, defer this root until the
[Operator cutover](../tf/README.md#cut-over-the-operator-url).
