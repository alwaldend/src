---
title: Fedora Cloud
---

The `:image` target fetches the Fedora Cloud base disk pinned in
`include.MODULE.bazel`.

[Upstream downloads](https://fedoraproject.org/cloud/download/)

## Publish to Yandex Cloud

```sh
bazel run //infra/images/defs/fedora_cloud:publish
```

The [Yandex Cloud publisher](../../../../tools/yc_image/README.md) uploads the pinned Fedora Cloud disk to
`images/<original filename>` in the private [Images bucket](../../yc/README.md).
It uses the managed storage key to sign a 30-minute download link for
Compute Cloud. The Images service account must be able to read and write
the encrypted object and create images in its folder.

Each run registers a new `fedora-cloud-YYYYMMDDhhmmss` image in the
`fedora-cloud` family using UTC. The command prints the image name and ID
when Compute reports `READY`. It retains the disk even if the import fails.
If the wait times out, check the operation in Compute Cloud before retrying.

Run the offline publication test with
`bazel test //tools/yc_image/...`.
