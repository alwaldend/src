---
title: Static site DNS
---

Cloudflare delegates `static-site.alwaldend.com` to Yandex Cloud DNS.
The parent records in `dnsconfig.json` and the public zone in `zone/`
use separate Terraform states. The zone can serve NS and SOA records
without an address or any running guests.

## Deployment order

1. Apply the [AppRole](../approle/README.md) policy for the global DNS
   credential. Use an existing site folder with its provisioning identity.
2. Review and apply `//infra/static_site/dns/zone:tf.apply` to create the
   public child zone. Check its nameservers before changing the parent.
3. Review and apply `//infra/static_site/dns:tf.apply` to publish the two
   global NS records. Confirm that public resolvers return both Yandex
   nameservers and a Yandex SOA record for the site.

Keep `publish_address` disabled while the site has no reserved address.
To publish the apex later, enable it in the checked-in zone configuration
and review the A record against the existing `static-site` address in the
project folder. Neither DNS root creates a load balancer or reserves an IP.

Run `bazel test //infra/static_site/dns/... //infra/dns:config_test`
and `bazel run //infra/dns:lint` to check the configuration offline.
