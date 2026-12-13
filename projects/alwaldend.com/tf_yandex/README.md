---
title: Public website on Yandex Cloud
description: Production and staging Nanos guests with persistent public ACME storage
---

The website AppRole manages separate production and staging VMs. Production
serves `alwaldend.com` and redirects HTTP and the HTTPS `www` alias to the
canonical HTTPS site. `host1.yc.website.alwaldend.com` reaches the same
guest for preflight checks. Each VM keeps its Let's Encrypt account and
certificates on a separate disk that survives boot image replacement.
Neither guest needs an external account binding.

## Deployment

[![Nanos boot image delivery, public website traffic and persistent ACME disks](assets/unikernel-deployment.svg)](assets/unikernel-deployment.svg)

Cloudflare delegates the origin zones to Yandex Cloud DNS. Each origin A
record follows its VM's dynamic public address. Clients connect directly
to the VM. After a stop and start outside Terraform, reconcile this root
to refresh the address.

[Mermaid source](unikernel-deployment.mmd)

## Production image

Build from the repository root with the release configuration. The builder
checks the boot image with a disposable copy of the labeled state volume.

```sh
bazel run --config=release //projects/alwaldend.com/cmd/server:build_production_images
```

Set `work` to the verified output directory. Both environments use the
website's private image transfer bucket with separate object prefixes.

```sh
bazel run //projects/alwaldend.com/tf_yandex:publish_image -- \
  --disk="$work/production.qcow2" --family=website-production \
  --prefix="production/$(sha256sum "$work/production.qcow2" | cut -d' ' -f1)"
```

Select the READY boot image in `production.tf`. Review the plan and the
interactive apply in this package. Verify the origin and apex against the
release render, and check redirects with a query string. To roll back,
select the previous boot image while retaining the ACME disk. During the
initial migration the public apex alias can be restored to
`download.alwaldend.com.` in the [DNS root](../dns/). The origin record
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
change can take one record TTL to reach clients. The OPS profile supplies
the private IP to both the guest and Terraform.

### Update staging

Run the image builder with host QEMU and qemu-img installed. It creates a
fresh OPS workspace, a labeled seed disk and a boot image. OPS needs the
local volume during every build to preserve the TFS mount. The builder
boots disposable snapshots with external networking disabled and checks
that the server opened its persistent volume. OPS supplies the CA bundle.

```sh
bazel run --config=release //projects/alwaldend.com/cmd/server:build_staging_images
```

Set `work` to the verified output directory printed by the builder.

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
