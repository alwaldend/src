---
title: Repository bucket
date: 2026-12-19
description: Private, versioned repository storage with Yandex Cloud KMS encryption
---

The `com-alwaldend-src-infra-repo-bucket` bucket has a 1 TB limit
(1,000,000,000,000 bytes). It keeps previous object versions without
an automatic expiry date. New uploads use a dedicated
KMS key by default. The key rotates annually and has deletion protection.
Keep the key and its old versions available to read retained objects.

## Direct S3 access

Use `https://storage.yandexcloud.net` in `ru-central1`. Anonymous object
reads, listings and configuration reads are disabled. Each Vault group
can read one S3 credential under
`secrets/alwaldend.com/vault1/approles/src_infra_repo_bucket/`.

| Vault group                     | Credential      | Access across the bucket                     |
| ------------------------------- | --------------- | -------------------------------------------- |
| `src_infra_repo_bucket_readers` | `readers`       | List and read current and previous versions  |
| `global_admins`                 | `global_admins` | List, read, upload and overwrite at any path |

The only initial reader is `src_infra_dev`, which provisions read-only
mounts on dev1 and secure1. Add further approved Vault entity names to
`reader_names` in the AppRole root (`approle/main.tf`) and reconcile that
root to grant access. General AppRole membership gives no access.

Each credential contains `bucket`, `access_key` and `secret_key`.
Use `infra_yc_bucket_auth` with the client's path to inject AWS credentials.
The two service accounts have separate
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
3. `//infra/repo_bucket/tf:tf` creates the key, bucket and two client accounts
   and publishes the credentials to Vault.
4. Reconcile `//infra/dev/ansible` to mount the bucket at `/srv/repo-bucket`
   on both hosts. Repeat this step after rotating the reader key.

Each group shares a key. When removing a member, revoke Vault access and
replace that group's `yandex_iam_service_account_static_access_key.client`
in the storage root. Removing membership alone leaves previously retrieved
S3 credentials usable. The component's protected Terraform state contains
the generated keys.

Use `bazel run <target>.plan` and `bazel run <target>.apply` for each root.
For offline checks, run `bazel test //infra/repo_bucket/... //infra/yandex_cloud/org1/tf:all`.
