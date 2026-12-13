---
title: Public staging on Yandex Cloud
description: Nanos staging guest with persistent public ACME storage
---

The website AppRole manages a dedicated VM for `www-staging.alwaldend.com`.
The guest serves HTTPS on port 443. Let's Encrypt validates the staging name
with TLS-ALPN-01. The initial TFS disk contains a marker and no credentials.
Nanos mounts it at `/data` and stores the ACME account and certificate cache
there. Terraform retains the disk across guest replacement.

The website DNS root delegates `yc.website-staging.alwaldend.com` and manages
the staging CNAME. This root updates the A record from the VM's dynamic
address. Reconcile this root after a stop/start outside Terraform. An address
change can take one record TTL to reach clients. The OPS profile supplies
the private IP to both the guest and Terraform.

## Update the guest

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
bazel run //projects/alwaldend.com/tf_yandex:publish_staging_image -- \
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
bazel run //projects/alwaldend.com/tf_yandex:publish_staging_image -- \
  --disk="$work/site-acme.qcow2" --family=website-site-acme --prefix=staging
```

Use the resulting ID only for the initial disk. Never publish an attached
disk or a copy containing ACME credentials.
