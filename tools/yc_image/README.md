---
title: Yandex Cloud image publisher
description: Register a prepared disk as a private Compute Cloud image
---

`//tools/yc_image` uploads an existing disk to Yandex Object Storage and
registers it in a Compute Cloud image family. The caller supplies the disk,
folder, bucket and service credentials. The command keeps the uploaded
object on success or failure.

```sh
bazel run //tools/yc_image -- \
  --disk /absolute/path/appliance.qcow2 \
  --bucket example-bucket --prefix releases --family appliance
```

Set `YC_FOLDER_ID` or pass `--folder-id`. Set `YC_SERVICE_ACCOUNT_KEY_FILE`
to the authorized service account key file and inject `AWS_ACCESS_KEY_ID`
and `AWS_SECRET_ACCESS_KEY` for the private bucket. Never pass key values
on the command line.

The object key is the optional prefix followed by the disk filename.
Pass `--sha256-file` with the disk's single-line `sha256sum` file to
verify the digest and basename before upload. This adds the digest
between the prefix and the filename, e.g. `releases/<sha256>/appliance.qcow2`.

By default the image name is the family and UTC timestamp joined with a
hyphen. Use `--name` to select an explicit name.

The publisher uses a 30-minute signed download link and waits up to
30 minutes for the import. Check the reported operation ID before retrying
an interrupted publication. Success requires a ready image and its ID.
