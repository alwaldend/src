---
title: Static site image publishing
description: Stage a boot disk privately and register it in Yandex Compute Cloud
---

Deployment uses a private Compute Cloud image in the `static-site`
family. The bucket stages the source disk while Compute imports it.
After one day the bucket expires uploads and aborts unfinished multipart
uploads. The imported image remains available for deployment by ID.

The `yc_image` Terraform root manages the private 10 GiB bucket and a
dedicated Yandex KMS key in `src-infra-static-site`. Object Storage
[encrypts uploads by default](https://yandex.cloud/en/docs/storage/operations/buckets/encrypt).
The key rotates annually. Terraform keeps separate Vault state under
`tf_backend/yc_image`.

## Prepare storage

The [site AppRole](../approle/README.md) and folder must exist first.
For an authorized setup, review `bazel run //infra/static_site/yc_image:tf.plan`
and use `bazel run //infra/static_site/yc_image:tf.apply` to create the
key and bucket. Terraform uses the folder account's IAM credentials.
Only the publisher also receives its S3 key from Vault. That account
needs permission to encrypt the upload and decrypt the signed download.
Never include keys, ACME data or site content in the boot image.

## Publish the guest

Run the following command for an authorized publication on a
[Linux amd64 build host](../README.md#build-the-guest).

```sh
bazel run --config=release //infra/static_site/yc_image:publish
```

Bazel builds the QCOW2 disk and checksum. The publisher verifies the
disk before upload and stores it at `images/<sha256>/static-site.qcow2`.
Running the command again requests another image, even for the same disk.
Building the target alone makes no cloud requests.

Save the image ID the [publisher](../../../tools/yc_image/README.md) prints alongside `READY`
for a separate hosting rollout. Publishing leaves the instance group
and DNS unchanged. If the import times out, check the operation ID
before retrying.

## Offline checks

Run `bazel test //infra/static_site/yc_image/... //tools/yc_image/...`
to check the Terraform configuration and exercise the publisher against
local test services.
