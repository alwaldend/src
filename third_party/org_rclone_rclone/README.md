---
title: Rclone
description: Pinned file-transfer client with Nextcloud WebDAV support
---

## Nextcloud file access

The repository packages the Rclone command-line client at
`//third_party/org_rclone_rclone:rclone`. Its WebDAV backend supports the
`nextcloud` vendor for listing, uploading, and downloading files.
Inspect the pinned client's backend help locally:

```sh
bazel run //third_party/org_rclone_rclone:rclone -- help backend webdav
```

For server URLs and remote configuration, see the upstream
[WebDAV and Nextcloud documentation](https://rclone.org/webdav/#nextcloud).
