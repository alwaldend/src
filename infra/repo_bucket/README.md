---
title: Repository bucket
date: 2026-12-19
description: Private, content-addressed repository storage with Yandex Cloud KMS encryption
---

The `com-alwaldend-src-infra-repo-bucket` bucket has a 1 TB limit
(1,000,000,000,000 bytes). Native versioning is suspended. The bucket policy
requires conditional writes with `If-None-Match: *` to prevent overwrites.
A SHA-256 SRI directory identifies each revision. New uploads use a dedicated
KMS key by default. The key rotates annually and has deletion protection.
Keep the key and its old versions available to read retained objects.

## Who publishes and who reads?

Both development machines, `dev1.dev.alwaldend.com` and
`secure1.dev.alwaldend.com`, use the same repository bucket setup.
Each has a [host rclone configuration](../dev/ansible/README.md#repository-bucket).

![Developers and CI use the same cache lookup. Uploads and downloads map the same path and SRI to an object key with a Base64URL directory.](assets/architecture.svg)

**Publishing.** The developer runs the project’s [upload target](#project-uploads).
AL uses the project AppRole to retrieve its writer key from
`vault.alwaldend.com`. The developer commits the [path and integrity value](#bazel-assets)
printed after the upload.

**Building.** Local builds and Forgejo CI jobs use the same pin. When
`rclone.file` needs an asset, Bazel checks its download cache by SHA-256.
On a miss, the pinned rclone client fetches the exact key. Bazel verifies
the SHA-256 and caches the file for reuse. The separate
[build action cache](../dev/README.md) stores build outputs.

Ansible supplies the same static reader key to both build accounts. Every
Forgejo job on `secure1` can read that key and reuse it off-host until revoked.

## Direct S3 access

Use `https://storage.yandexcloud.net` in `ru-central1`. Anonymous object
reads, listings and configuration reads are disabled. Each of the following groups
can read one S3 credential under
`secrets/alwaldend.com/vault1/approles/src_infra_repo_bucket/`.

| Vault group                     | Credential      | Access across the bucket                    |
| ------------------------------- | --------------- | ------------------------------------------- |
| `src_infra_repo_bucket_readers` | `readers`       | List and read current and previous versions |
| `global_admins`                 | `global_admins` | List, read and create at any path           |

The only initial reader is `src_infra_dev`, which provisions the reader
configurations on dev1 and secure1. Add further approved Vault entity names to
`reader_names` in the AppRole root (`approle/main.tf`) and reconcile that
root to grant access. General AppRole membership gives no access.

Each credential contains `bucket`, `access_key` and `secret_key`.
Use `infra_yc_bucket_auth` with the client's path to inject AWS credentials.
The two bucket-wide service accounts have separate
[bucket roles](https://yandex.cloud/en/docs/storage/security/index) and
[KMS permissions](https://yandex.cloud/en/docs/storage/concepts/encryption).
Neither client credential permits deletion or bucket administration.

## Provisioning order

After the shared Vault mounts and `global_admins` group exist, review each
Terraform plan and apply it with separate authorization before moving on.

1. `//infra/repo_bucket/approle:tf` creates the standalone
   `src_infra_repo_bucket` AppRole, reader group and Vault access policies.
2. `//infra/yandex_cloud/org1/tf:tf` provisions the folder, service account
   and credentials in Vault. Confirm that existing folders are preserved.
3. `//infra/repo_bucket/tf:tf` creates the key, bucket and client accounts
   and publishes the credentials to Vault.
4. Reconcile `//infra/dev/ansible` to install `/etc/repo-bucket.conf`
   on both hosts. Repeat this step after rotating the reader key.

Each bucket-wide group shares a key. When removing a member, revoke Vault access and
replace that group's `yandex_iam_service_account_static_access_key.client`
in the storage root. Removing membership alone leaves previously retrieved
S3 credentials usable. The component's protected Terraform state contains
the generated keys.

Use `bazel run <target>.plan` and `bazel run <target>.apply` for each root.
For offline checks, run `bazel test //infra/repo_bucket/... //infra/yandex_cloud/org1/tf:all`.

## Project uploads

The AppRole root declares each upload identity's `repo_bucket_prefix` and
adds the identity to `src_infra_repo_bucket_writers`. The storage root reads
direct members and their metadata. Each `src_repo_writer_<name>` AppRole
can read only its key at `writers/<name>` under the bucket's Vault path.
Operators can bootstrap these roles through AL. Use the project identity
for uploads. Keep writer credentials out of reader configurations.

Object Storage requires both IAM and bucket policy access. The policy
limits each project to `PutObject` under its own directory and KMS allows
encryption only. Preserve the separate reader, global uploader and Terraform
permissions when changing the policy. The folder administrator needs full
bucket management to refresh provider settings including logging.

Run the project's [upload target](../../tools/rclone/README.md#publish-a-file)
with the local file and optional package-relative `--path`. It uses
conditional creation and skips destination probes for write-only credentials.
Build the consuming target to verify the new pin.

## Bazel assets

Pin each asset with [rclone.file](../../tools/rclone/README.md#read-from-the-repository-bucket)
in the consuming component's `include.MODULE.bazel`. Copy the checkout-relative
`path` and standard SHA-256 `integrity` value from the upload command. For a
new revision at the same path, change only `integrity`.

For example, the pin for `data/blender/scenes.blend` uses
`sha256-3uar4xBUzYgvzvoMVOciCAwJJ3nq3MCXuuCLptS4Z+E=`. Its object key is

```text
src/data/blender/scenes.blend/sha256-3uar4xBUzYgvzvoMVOciCAwJJ3nq3MCXuuCLptS4Z-E/scenes.blend
```

Use unpadded Base64URL only for the directory. Keep the original filename.
The migration retired the 79 previous digest-in-filename keys. To rebuild
an older revision without cached bytes, use a [local override](../../tools/rclone/README.md#try-a-local-revision)
with the matching asset. Retain prior SRI revisions for subsequent updates.
