---
title: rules_soong
description: Run the Android platform build driver from Bazel
statuses:
  - active
---

`soong_build` runs the source tree's `build/soong/soong_ui.bash` from the
Android root. It passes the same build mode as Android's `m` command.
Soong handles graph generation and execution. The action skips interactive
shell setup, vendor setup hooks and `lunch`.

## Declare a build

The following example assumes the caller supplies a complete Android tree
and a set of standalone Linux host tools. Replace the build identity and
output path with values for your release and product.

```starlark
load("//tools/rules_soong:defs.bzl", "soong_build")

soong_build(
    name = "system",
    srcs = [":android_sources"],
    artifacts = ["target/product/emulator64_x86_64/system.img"],
    build_datetime = "1796860800",
    build_number = "2026121000",
    goals = ["systemimage"],
    product = "sdk_phone64_x86_64",
    release = "cur",
    tools = [":host_tools"],
    variant = "userdebug",
)
```

- Supply one Bazel tree artifact or files preserving their paths under a
  single Android root. Include prebuilts and generated source inputs.
  A recursive glob stops at nested Bazel packages and can omit required files.
- Each tool appears on a private `PATH` under its basename. Include bootstrap
  utilities such as `dirname`, `uname` and `date` required by the checkout.
  The Linux execution platform still supplies `/bin/bash`, system libraries
  and kernel facilities. Host probes can affect a build.
- Omit `goals` for the default build. Each artifact must be a regular file
  relative to `OUT_DIR`. The output under `bazel-bin` keeps that path below
  the target name. A missing output or a failed command fails the action.

## Caching and verification

The action requests network isolation and disables remote execution and
remote caching. Bazel can reuse the complete result locally. A cache miss
starts with fresh output, home and temporary directories. Ninja intermediate
state is discarded. Changes to undeclared host facilities can require cache
invalidation.

Run `bazel test //tools/rules_soong/...` to exercise the launcher with a
small stand-in driver. The fixture checks the invocation and output contract.
A full Android source checkout and host tool set are still needed to build
a [GrapheneBook](../../projects/graphenebook/README.md) image.
