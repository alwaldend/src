---
title: Cuttlefish CLI
description: Run the pinned Cuttlefish virtual device client on Linux x86-64
---

Inspect the client and its commands without building Android.

```sh
bazel run //tools/cvd -- version
bazel run //tools/cvd -- help
```

The [third-party package](../../third_party/com_github_google_android_cuttlefish/README.md)
pins the executable. Running the client creates state under `/var/tmp/cvd`.
Starting a device requires [Cuttlefish host setup](https://source.android.com/docs/devices/cuttlefish/get-started).
