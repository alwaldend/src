---
title: Static site publisher
description: Publish a startup document or a rendered site using rclone
---

The publisher uses a caller-configured rclone remote named `remote`.
It reads the `config` and `content` bucket names from a JSON manifest.
The caller supplies credentials through the environment.

Use [the hosting targets](../../infra/static_site/README.md#publish-or-roll-back-one-site)
for the managed deployment.

## Commands

With the remote configured, pass absolute paths to both manifests.
The site command accepts a rendered directory relative to the caller
or an absolute path.

```sh
bazel run //tools/static_site_publisher -- \
    --buckets="$BUCKETS" --config="$CONFIG" config
bazel run //tools/static_site_publisher -- \
    --buckets="$BUCKETS" --config="$CONFIG" site --host="$HOST" --dir="$SITE_DIR"
```

Add `--dry-run` to preview either operation. The config command copies
the startup document to `config.json`. The site command requires a
hostname in that document and a regular `index.html`. It rejects symlinks
and special files. It uploads a fresh `sites/<host>/releases/<id>/` tree
and writes `sites/<host>/current.json` last. A failed transfer can leave
an unreferenced release. The tool preserves older releases for rollback.
