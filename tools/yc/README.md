---
title: Yandex Cloud CLI
description: Run the pinned yc binary directly or with an AL service account
---

```sh
bazel run //tools/yc -- version
bazel run //tools/yc -- --help
```

The alias runs the [pinned CLI](../../third_party/cloud_yandex_yc/README.md)
with the caller's environment. For infrastructure diagnostics, use a component
AL target as described in the [infrastructure skill](../agents/skills/repo-infra/SKILL.md#yandex-cloud-cli).
Its service account helper creates a private profile for one invocation.
