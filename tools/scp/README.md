---
title: SCP
description: Host SCP client wrapped by AL
---

`scp_binary` runs the host's `scp` from PATH through `al_binary_run`.
Load it from `//tools/scp:defs.bzl` to configure AL credential injection.
Arguments supplied at invocation are appended to the target's fixed arguments.

Run `bazel run //tools/scp -- <arguments>` to use the host client directly.
