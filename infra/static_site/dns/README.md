---
title: Static site DNS
---

The DNS configuration aliases `static-site.alwaldend.com` to
`yc.static-site.alwaldend.com`. Cloudflare owns the CNAME and delegates
only its target to Yandex Cloud DNS. The instance group registers the
public IPv4 addresses of its VMs at that zone apex. With zero VMs there
is no site address. Neither DNS root manages an IP or a load balancer.

## Switching the existing delegation

The original site name is itself delegated. A [CNAME cannot coexist
with its NS records](https://yandex.cloud/en/docs/dns/concepts/resource-record#cname).
Use the site [AppRole](../approle/README.md) and review each authorized
Terraform operation separately.

1. Review the full zone plan. Create the origin first so the parent never
   delegates to a deleted zone. Check both Yandex nameservers directly
   for the new SOA.

   ```sh
   bazel run //infra/static_site/dns/zone:tf.apply -- -target=yandex_dns_zone.origin
   ```

2. Review the full parent plan. Move both NS records before creating the
   CNAME. These targeted applies are only needed for the initial cutover.

   ```sh
   bazel run //infra/static_site/dns:tf.apply -- \
     '-target=module.dns.cloudflare_dns_record.records["yc_ns1/NS/global"]' \
     '-target=module.dns.cloudflare_dns_record.records["yc_ns2/NS/global"]'
   ```

3. Verify the parent delegates only the origin. Review and apply the full
   `//infra/static_site/dns:tf.apply` to publish the CNAME.
4. Confirm the old zone has no application records. Review and apply the
   full `//infra/static_site/dns/zone:tf.apply` to delete the empty
   `static-site` zone. Verify both full plans show no changes. Check the
   public CNAME and origin NS records. An A record appears only when a VM
   registers an address.

Run `bazel test //infra/static_site/dns/... //infra/dns:config_test`
and `bazel run //infra/dns:lint` to check the configuration offline.
