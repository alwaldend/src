## Skeleton rollout on 2026-12-15

The standalone AppRole apply from merged revision
`5a128aa223ca9d88382588d072c3cb888290f5a8` added eight resources with
no updates or deletions. The subsequent plan showed no changes. The
component Vault wrapper confirmed read capability on the provisioning
account path without retrieving a key.

The first shared Vault apply found a stale plan lock from 2026-12-14.
After confirming the originating host had no Terraform process and
rechecking the lock identity, the authorized `:tf.force_unlock` operation
released that lock. The shared apply added the static site entity to
`approles` and its derived `truenas_user` group. It changed only those
two Vault memberships. Live reads confirmed both memberships, the full
follow-up plan showed no changes and the backend was unlocked.

The Yandex provider issued a version check connectivity warning during
the shared Vault runs. Both completed successfully. This rollout made no
changes to NAS accounts, the new DNS policy, Yandex resources or DNS records.

## Project folder

The full organization plan proposed 27 creations for three projects.
The static site module alone created nine resources, including
the folder and its standard provisioning credentials in Vault. The full
follow-up plan had only 18 unrelated additions for the llama and vllm
folders. Neither was applied.

## Partial hosting apply

The initial apply reached 16 resources before the cloud rejected the
IPv4 reservation at the `vpc.externalStaticAddresses.count` quota.
The hosting state listed the group, two service accounts, four IAM
bindings, two buckets with two grants, and five network resources.
The group had fixed size zero and an empty instance list. No public
address or load balancer was created.

The intended rollout was DNS only. Hosting operations stopped after
the scope clarification. The DNS roots use separate backends. The
existing resources were left in place during the initial DNS rollout.

## Offline verification

Mocked plans check one guest, IAM metadata, rejection of a private origin
and a pinned image in the site folder. The foreign-image test failed
before the image check was added. The mock now rejects a missing image,
an image from another folder or family and an unfinished import.
The address and DNS record can be provisioned without an image.

The storage test caught missing ACME encryption and then rejected a
configuration that also encrypted public site files. It verifies both
bucket names, the ACME bucket's default key and the guest's encryption
and decryption grant. No live objects were inspected or changed.

## Separate bucket resources

Two offline Terraform test runs shared mock state. Moving the indexed
buckets and grants from `be91a3c23` to their named addresses showed four
moves with zero additions, changes or deletions. Starting from the
unencrypted configuration at `89427893f` added the ACME key and its
grant, updated the ACME bucket in place and destroyed nothing. Giving
the guest content write permission in a test copy failed the read-only
assertion.

## Scoped rollout on 2026-12-15

The cloud had capacity for one additional reservation. The existing
reservations belonged to running VMs. The scoped apply added a static
address, an A record at the CNAME target, an ACME key and a guest key
grant. It enabled ACME encryption in place and destroyed nothing.
Terraform required both source and destination addresses of the four
moves in the targeted migration. State then showed both named buckets
and both named grants. The temporary declarations were removed.

At 17:30 UTC the storage API confirmed both bucket names and denied
anonymous access. The guest had read-only content access and read and
write access to ACME. Only ACME had a default KMS encryption rule.
No object data was read or written. The site folder had no VM and the
existing group's boot image was unchanged.

The scoped plan remained clean after migration cleanup. The full plan
stopped at the required image check. The site folder had no published
image. Leave the existing group, subnet route, gateway and controller
roles in place until the separate group rollout. Supply the published
image ID and review the full plan then. The provider version check was
unreachable, but provisioning and state refresh succeeded.

## Separate Caddy state and configuration on 2026-12-15

The three-bucket test failed with the combined bucket. All eight mock
scenarios then passed with separate content, state and config grants.
The tests check config versioning, independent default encryption keys,
decrypt-only config access and read-write ACME state.

Before retirement the original ACME bucket held no objects, versions,
delete markers or unfinished multipart uploads. Yandex returned HTTP 500
while clearing the ACL. The storage API then showed an empty ACL, but
Terraform still tracked the grant. The recovery apply dropped the stale
grant entry and destroyed only the empty bucket. The one-time removal
declaration was then removed. At 17:53 UTC the bucket list and Terraform
output both showed only the content bucket. The ACME key was retained.

The storage plan proposed six additions and no changes or deletions.
These are the state and config buckets, their grants, the config key
and its decryption grant. They were not applied. The full plan still
requires an image and includes the deferred network and controller changes.

## Hosting and startup configuration on 2026-12-15

The configuration prerequisite apply created the versioned bucket,
its KMS key and the guest read and decrypt grants. The authorized
remaining apply created ACME storage, changed the controller roles
and removed the old empty instance group. Yandex rejected deletion
of the attached route table. A scoped Terraform recovery detached
the subnet first. The full apply then removed the route table and
gateway and recreated the group with the published image, reserved
address and zero capacity. A full plan showed no changes.

The guest loader rejected an empty site list and accepted the publisher's
checked-in configuration. A release Hugo build contained 7,492 files
within the 1 MiB per-file limit, totaling about 195 MiB. The shared cache
allows 256 MiB and 8,192 entries. The actual hit rate depends on traffic.

The config bucket had versioning and KMS encryption enabled and no
previous versions. The rclone target published one JSON version.
A metadata read confirmed KMS encryption and the decrypted bytes
matched the initial file for `static-site.alwaldend.com`.

After adding `alwaldend.com`, the publisher wrote a second KMS-encrypted
version. Its decrypted bytes matched the two-host configuration. A fresh
Terraform plan confirmed zero capacity. No VM required a restart.
Content and production DNS were unchanged at this step.

The guest configuration test previously rejected a valid alternate site
list because its assertions named both production hosts. The same test
now accepts the published file and the alternate list. Separate tests
cover hostname authorization and independent releases with fixture data.

## Production rollout on 2026-12-15

The published release contained 7,517 files. Object names, sizes and
checksums matched the production build. The versioned configuration
also matched its source and redirected `www` to the apex. A separate
site without a release continued to return 503 without affecting the apex.

The single guest read the configuration and release with its service
account. Object Storage retained certificates for the apex and both
configured subdomains. The group detected a nonresponsive HTTPS port
and restarted the stalled DHCP guest. After the fixed-address rollout,
the site and DNS plans showed no further changes. The Hugo build linked
both light and dark architecture SVGs and the Mermaid source.
