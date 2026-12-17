---
title: Static site
date: 2026-12-15
description: Direct static site hosting on Yandex Cloud Instance Groups
---

## Architecture

[![The Nanos VM uses an IAM token from Yandex Cloud metadata to read site files and configuration and store ACME state. Vault supplies S3 credentials to the publisher.](docs/assets/architecture.svg)](docs/assets/architecture.svg)

[Mermaid source](docs/architecture.mmd)

The Terraform root in `infra/static_site/yc` runs **one VM** in
`ru-central1-a`. The [DNS project](dns/README.md) delegates
`yc.static-site.alwaldend.com` and aliases `static-site.alwaldend.com`
to it. The [website DNS root](../../projects/alwaldend.com/dns/README.md)
owns the production alias. Clients connect directly to the reserved IPv4
address. The guest and Terraform read the same private IPv4 address
from `ops.json`. A change to this address requires a new boot image.

The [instance template](https://yandex.cloud/en/docs/compute/operations/instance-groups/create-with-fixed-ip)
assigns the public address directly to one VM. Its security group allows
inbound TCP only on ports 80 and 443. Keep expansion at zero because
only one VM can hold the address. Replacements can interrupt service.

The group [checks TCP port 443](https://yandex.cloud/en/docs/compute/concepts/instance-groups/autohealing)
every ten seconds. Three consecutive failures flag the instance for
recovery. A TCP connection alone cannot verify the certificate, release
or response body. Test the public HTTPS response separately.

## Credentials and storage

- The [Vault AppRole](approle/README.md) authenticates the publisher and
  provisioning tools. The publisher reads its S3 credentials from Vault.
- The group controller can manage VMs and public addresses and attach
  the guest service account. Only Terraform updates DNS.
- The instance template in `yc/group.tf` enables [VM service account tokens](https://yandex.cloud/en/docs/compute/operations/vm-connect/auth-inside-vm).
  The guest needs no static S3 keys, Vault access or second disk.

The `buckets` output identifies three private buckets. Terraform protects
all three and both KMS keys from destruction.

| Bucket    | Contents                           | Guest access                 | Protection                                  |
| --------- | ---------------------------------- | ---------------------------- | ------------------------------------------- |
| `content` | Files intended for public delivery | List and read                | No KMS key required                         |
| `state`   | ACME certificates and keys         | List, read, write and delete | ACME key, encrypt and decrypt               |
| `config`  | Server configuration               | List and read                | Versioning and a separate key, decrypt only |

[Default encryption](https://yandex.cloud/en/docs/storage/concepts/encryption)
covers new state and config writes. Both keys rotate annually. Publish
configuration with a separate identity that can write to `config` and
encrypt with its key. Keep earlier versions for rollback.

Yandex's encryption guide lists `storage.configurer`. The guest lacks
this [bucket management role](https://yandex.cloud/en/docs/storage/security/)
because it can change access policies and lifecycle rules. Before serving
traffic, verify an encrypted ACME write, read and delete with guest
credentials. Confirm that content and configuration reads succeed and
that writes and deletes fail for both buckets.

## Build the guest

On Linux amd64, install `qemu-img` for the build and
`qemu-system-x86_64` for the boot test.

```sh
bazel build --config=release //infra/static_site:build_image
bazel test --config=release //infra/static_site:boot_test
```

The [`ops_image` rule](../../tools/ops/README.md#build-a-guest-disk)
packages the static Go server, Nanos and public CA certificates using
`ops.json`. The guest uses the VM clock and runs Go with one scheduler
processor and cooperative preemption. The build checks the disk in a
local Bazel sandbox with network access blocked. Bazel writes
`static-site.qcow2` and `static-site.qcow2.sha256` under
`bazel-bin/infra/static_site/`.

The separate test checks the digest and boots a disposable snapshot
without guest egress. It verifies that the server waits for configuration
and keeps retrying during a 90-second boot when metadata is unavailable.
The test saves `boot.log` in the Bazel test outputs. To [publish the image](yc_image/README.md#publish-the-guest), run
`bazel run --config=release //infra/static_site/yc_image:publish`.
Publication leaves the instance group unchanged.

## Configure hostnames

Edit [`config.json`](config.json) to set the hostname allowlist and cache
limits. Use lowercase names you control and point them at the guest.
Use `redirects` to map an alias such as `www.alwaldend.com` to a host in
`sites`. The guest obtains a certificate for each alias and redirects to
the HTTPS site with the same path and query. Aliases need no release.
Keep credentials out of this public file. Verify it with the guest loader,
then publish it to the private config bucket for an authorized rollout.

```sh
bazel test //infra/static_site/cmd/server:server_test
bazel run //infra/static_site:publish_config
```

The [publisher](../../tools/static_site_publisher/README.md) runs rclone
with the folder's storage credentials from Vault. Each config upload writes
a new version of `config.json`. Preview it with `-- --dry-run`.

At boot the guest obtains an IAM token from the GCE-compatible metadata
endpoint. It uses [bearer authentication for S3](https://yandex.cloud/en/docs/storage/api-ref/authentication)
and refreshes the token before expiry.
It reads `config.json` at startup. It retries without opening listeners if the list
is unavailable or invalid. Publish the new configuration and restart
running guests to change hostnames or cache limits. A new VM reads the
latest version at boot. Neither change requires rebuilding the image.
The image, Terraform and publisher share the bucket names in `cmd/server/buckets.json`.

The server accepts the Let's Encrypt terms and uses Go's `autocert`
to obtain and renew certificates for configured names. The state bucket
holds private keys and certificates under `acme/`. Port 80 handles ACME
challenges and redirects to HTTPS. On port 443, `GET` and `HEAD` read
the matching file in that site's active release. A trailing slash selects
`index.html`. There is no admin API.

## Publish or roll back one site

Each site has its own pointer and immutable release directories in the
content bucket. Use a separate publishing identity with write access to
that site's prefix. The VM only reads content. The sites share the same
guest identity and bucket, so use this setup for sites under common
administration.

Set `SITE_DIR` to the rendered site directory. It must contain a regular
`index.html` and no symlinks. Build it for the intended host and exclude
drafts. The main Hugo production build targets `https://alwaldend.com`.
The [production DNS record](../../projects/alwaldend.com/dns/README.md)
points to the group's origin. A new release for the apex also serves
visitors redirected from `www.alwaldend.com`.

```sh
bazel run //infra/static_site:publish_site -- \
    --host=alwaldend.com --dir="$SITE_DIR"
```

The target accepts a hostname from `config.json` and prints its new release
ID. Add `--dry-run` to preview the upload. It copies into a fresh
`sites/<host>/releases/<id>/` prefix, then writes `sites/<host>/current.json`.
The guest checks each pointer independently
every 15 seconds and verifies the new release's `index.html` before
switching. Requests already in progress finish against their original
release. On a failed check the site keeps its last verified release in
memory. Without one it returns HTTP 503. Keep old releases for rollback.
To roll back, overwrite only that site's `current.json` with the earlier
ID, for example `{"release":"v41"}`. Content changes require no VM restart.

A page and its assets can be requested on either side of a switch. Keep
assets referenced by older pages available in the new release for as
long as clients may cache those pages.

## File cache

The optional `cache` object in `config.json` sets a shared budget for
all sites. Omit it to disable file caching. All three values must be
positive integers and `max_file_bytes` cannot exceed `max_bytes`.
Invalid settings prevent startup.

The checked-in configuration allows 256 MiB of file bodies and 8,192 entries.
The guest evicts the least recently used files first. A complete `GET`
for a file up to 1 MiB can satisfy later `GET` and `HEAD` requests.
Larger files, unknown lengths, errors and responses marked `private` or
`no-store` bypass this cache. Browser caching follows the object's
`Cache-Control` header.

The cache uses the full object key, including hostname and release ID.
A release switch immediately selects different keys. Never overwrite
files within a published release. A rollback can reuse cached entries
from an earlier release. A restart clears the in-memory cache.

## Rollout order

1. Reconcile the standalone AppRole, shared Vault membership and project
   folder in the [documented order](approle/README.md). Stage the public
   origin zone in that folder before planning the group.
2. Set `IMAGE_ID` to the immutable ID returned by the
   [image publisher](yc_image/README.md). Terraform checks that the
   image is ready and belongs to the `static-site` family in this folder.
   The group needs a boot image even at zero capacity.
   Review the plan with
   `bazel run //infra/static_site/yc:tf.plan -- -var="image_id=$IMAGE_ID"`.
   Publish the host configuration and a release for each content site.
   Use the same image ID for an authorized interactive apply.
3. Verify that the single guest's
   public address matches the origin A record. Check HTTPS and release
   polling again after several minutes. A running VM can stop responding.
   Test website and config reads and ACME writes after the first credentials expire
   and certificate reuse after a restart. Check the HTTP redirect, HTTPS
   certificate and a missing object. Confirm the guest serves only the
   configured hostnames.

## Offline checks

Run `bazel test //infra/static_site/...` to boot the guest, exercise the Go server
with local metadata and storage fixtures and check Terraform formatting,
schemas, mock plans and OpenSpec.
