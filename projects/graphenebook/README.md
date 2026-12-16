---
title: GrapheneBook
description: Planned GrapheneOS image for desktop computers
statuses:
  - maintenance
tags:
  - android
---

GrapheneBook pins the GrapheneOS sources for a planned desktop image.
Hardware selection and a bootable image are still pending.

## Update the source lock

`repo.xml` is a native Android Repo manifest. Its `submanifest` points
to the GrapheneOS manifest repository at a specific Git commit. To change
releases, verify the [GrapheneOS release](https://grapheneos.org/releases)
tag and put its commit ID in the `revision` attribute. Build the lock to resolve the release
without editing the workspace. Run the updater to write it, then check freshness.

```sh
bazel build //projects/graphenebook:repo_lock
bazel run //projects/graphenebook:repo_lock.update
bazel test //projects/graphenebook:repo_lock_test
```

Review and commit `repo.xml` and `repo.lock.xml` together. The updater
fetches the manifest repository without downloading the OS projects. The
lock records their exact commits, paths and file mappings.

## Fetch the sources

`bazel fetch --repo=@grapheneos` requests the full locked checkout, which
requires substantial disk space and network access. The
[Repo rule](../../tools/rules_repo/README.md) checks freshness before
synchronizing and removes Git metadata afterwards. The native child
directory `android/` becomes the root of Bazel's `checkout/` tree.
