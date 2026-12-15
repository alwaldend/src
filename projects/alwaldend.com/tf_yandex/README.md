---
title: Public website on Yandex Cloud
description: Staging and retained production guests with separate ACME storage
---

The website AppRole manages the staging VM and the previous production
origin at `host1.yc.website.alwaldend.com`. The [current production deployment](../README.md#deployment)
uses the separate static site group. This root retains the old guest for
rollback. Each VM keeps its Let's Encrypt account and
certificates on a separate disk that survives boot image replacement.
Neither guest needs an external account binding.

## Deployment

The diagram shows the original, disk-backed deployment.

[![Nanos boot image delivery, public website traffic and persistent ACME disks](assets/unikernel-deployment.svg)](assets/unikernel-deployment.svg)

Cloudflare delegates the origin zones to Yandex Cloud DNS. Each origin A
record follows its VM's dynamic public address. Clients connect directly
to the VM. After a stop and start outside Terraform, reconcile this root
to refresh the address.

[Mermaid source](unikernel-deployment.mmd)

## Previous production image

Set `work` to the directory containing a verified, prebuilt website
image. It must support the configured private address, public names and
persistent ACME volume. The single-disk static site image uses a different
storage layout. Both environments use the
website's private image transfer bucket with separate object prefixes.

```sh
bazel run //projects/alwaldend.com/tf_yandex:publish_image -- \
  --disk="$work/production.qcow2" --family=website-production \
  --prefix="production/$(sha256sum "$work/production.qcow2" | cut -d' ' -f1)"
```

Select the READY boot image in `production.tf`. Review the plan and the
interactive apply in this package. Verify the origin and apex against the
release render, and check redirects with a query string. To roll back,
select the previous boot image while retaining the ACME disk. To return
public traffic to this guest, restore the apex alias to
`host1.yc.website.alwaldend.com.` in the [DNS root](../dns/). The origin record
stays available independently of that alias.

## Staging

The staging VM serves `www-staging.alwaldend.com`.
The guest serves HTTPS on port 443. Let's Encrypt validates the staging name
with TLS-ALPN-01. The initial TFS disk contains a marker and no credentials.
Nanos mounts it at `/data` and stores the ACME account and certificate cache
there. Terraform retains the disk across guest replacement.

The website DNS root delegates `yc.website-staging.alwaldend.com` and manages
the staging CNAME. This root updates the A record from the VM's dynamic
address. Reconcile this root after a stop/start outside Terraform. An address
change can take one record TTL to reach clients. Terraform pins the private
address expected by the existing guest.

### Update staging

Set `work` to the directory containing the verified staging image.

```sh
bazel run //projects/alwaldend.com/tf_yandex:publish_image -- \
  --disk="$work/staging.qcow2" --family=website-staging \
  --prefix="staging/$(sha256sum "$work/staging.qcow2" | cut -d' ' -f1)"
```

Set the boot image ID in `staging.tf` to the returned READY image. Review
`:tf.plan` and the interactive `:tf.apply` in this package. Keep the existing
state disk. To roll back, select the previous boot image. Uploaded objects
expire after one day. Compute keeps its imported copies.

## Initial storage

For a new installation, provision only the private transfer bucket before
publication. Publish the verified seed only once.

```sh
bazel run //projects/alwaldend.com/tf_yandex:publish_image -- \
  --disk="$work/site-acme.qcow2" --family=website-site-acme --prefix=staging
```

Use the resulting ID only for the initial disk. Never publish an attached
disk or a copy containing ACME credentials.
