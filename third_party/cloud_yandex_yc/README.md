---
title: Yandex Cloud CLI
description: Run yc through Bazel on Linux x86-64
tags:
  - binary_toolchain
---

Run the pinned [Yandex Cloud CLI](https://yandex.cloud/en/docs/cli/quickstart)
without installing it on the host. Pass CLI arguments after the separator.

```sh
bazel run //third_party/cloud_yandex_yc:yc -- version
bazel run //third_party/cloud_yandex_yc:yc -- --help
```
