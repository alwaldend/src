---
title: rsync
description: Host rsync client wrapped by AL
---

`rsync_binary` runs the host's `rsync` from PATH through `al_binary_run`.
Load it from `//tools/rsync:defs.bzl` to configure AL credential injection.
Arguments supplied at invocation are appended to the target's fixed arguments.

Run `bazel run //tools/rsync -- <arguments>` to use the host client directly.

Remote transfers also require rsync on the remote host.
