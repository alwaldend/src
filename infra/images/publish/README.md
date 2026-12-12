---
title: Image publishing
description: Publish the Fedora Cloud image to Proxmox and Yandex Cloud
---

## Publish to Proxmox

```sh
bazel run //infra/images/publish:deploy_proxmox
```

## Publish to Yandex Cloud

```sh
bazel run //infra/images/publish:deploy_yc
```

Packer imports the pinned Fedora Cloud disk into the `fedora-cloud` image
family. Each run creates a timestamped Compute Cloud image and retains the
disk at `images/<original filename>` in the [Images bucket](tf/README.md).

The publishing service account needs permission to create Compute Cloud
images, read and write the encrypted disk, and create and delete its own
static access keys. The Yandex plugin creates a temporary key for the upload.
After a failed import, check for a leftover temporary key before retrying.

Validate the template without Vault or cloud access with
`bazel test //infra/images/fedora_cloud/packer:yc_validate_test`.
