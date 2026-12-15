---
title: Static site DNS
---

The DNS configuration aliases `static-site.alwaldend.com` to
`yc.static-site.alwaldend.com`. Cloudflare owns the CNAME and delegates
only its target to Yandex Cloud DNS. The [hosting root](../README.md)
reserves a static public IPv4 address and publishes the origin A record
even when the instance group has no members.

## Verification

The [site AppRole](../approle/README.md) provides separate state for the
Yandex origin and the Cloudflare records. Review the zone first with
`bazel run //infra/static_site/dns/zone:tf.plan` and the parent with
`bazel run //infra/static_site/dns:tf.plan`. Verify that the public name
returns the CNAME and that both Yandex nameservers return the reserved
address for its target. A DNS answer alone does not establish that the
site is serving traffic.

Run `bazel test //infra/static_site/dns/... //infra/dns:config_test`
and `bazel run //infra/dns:lint` to check the configuration offline.
