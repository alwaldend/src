---
title: Static site
date: 2026-12-15
description: Direct static site hosting on Yandex Cloud Instance Groups
---

The Terraform root in `infra/static_site/yc` defines a fixed group of
**zero VMs** in `ru-central1-a`. Hosting reserves a public IPv4 address
and publishes it at the apex of the `static-site-origin` zone. The
[DNS project](dns/README.md) owns that zone and the CNAME from
`static-site.alwaldend.com`. DNS resolves at zero capacity, but there
is no VM to serve requests.

The [instance template](https://yandex.cloud/en/docs/compute/operations/instance-groups/create-with-fixed-ip)
assigns the same address directly to one VM. Its security group allows
inbound TCP only on ports 80 and 443. Keep expansion at zero because
only one VM can hold the address. Replacements can interrupt service.

## Credentials and storage

- The [Vault AppRole](approle/README.md) authenticates the provisioning
  tools. The group controller can manage VMs and public addresses and
  attach the guest service account. Only Terraform updates DNS.
- The instance template in `yc/group.tf` enables [IMDSv2 and temporary STS credentials](https://yandex.cloud/en/docs/compute/api-ref/Instance/create#yandex.cloud.compute.v1.MetadataOptions).
  The guest needs no static S3 keys, Vault access or second disk.

The `buckets` output identifies three private buckets. Terraform protects
all three and both KMS keys from destruction.

| Bucket    | Contents                           | Caddy access                 | Protection                                  |
| --------- | ---------------------------------- | ---------------------------- | ------------------------------------------- |
| `content` | Files intended for public delivery | List and read                | No KMS key required                         |
| `state`   | ACME certificates, keys and locks  | List, read, write and delete | ACME key, encrypt and decrypt               |
| `config`  | Caddy configuration                | List and read                | Versioning and a separate key, decrypt only |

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

## Rollout order

1. Reconcile the standalone AppRole, shared Vault membership and project
   folder in the [documented order](approle/README.md). Stage the public
   origin zone in that folder before planning the group.
2. Set `IMAGE_ID` to the immutable ID returned by the
   [Caddy image publisher](yc_image/README.md). Terraform checks that the
   image is ready and belongs to the `static-site` family in this folder.
   The group needs a boot image even at zero capacity.
   Review the plan with
   `bazel run //infra/static_site/yc:tf.plan -- -var="image_id=$IMAGE_ID"`.
   Check removal of the earlier target group, gateway, route table
   and load balancer permission. Use the same image ID for an authorized
   interactive apply at zero capacity.
3. Increase capacity to one VM in a separate change. Verify that its
   public address matches the origin A record and that HTTPS works.
   Test website and config reads and ACME writes after the first credentials expire
   and certificate reuse after a restart. Confirm the admin API requires
   mutual TLS on every route, rejects missing or untrusted client
   certificates and has no unauthenticated listener. Public site visitors
   need no client certificate.

## Offline checks

Run `bazel test //infra/static_site/...` to check Terraform formatting
and schemas, the mock hosting graph and OpenSpec offline.
