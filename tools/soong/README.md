---
title: soong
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
load("//tools/soong:defs.bzl", "soong_build")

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

## Incremental development

Bazel uses the local worker by default, including in CI. It can reuse
Ninja and Microfactory intermediates across source edits. For a production
build or a clean comparison, disable incremental execution. The second
command below gives the driver an empty `OUT_DIR` on a cache miss.

```sh
bazel build //tools/soong/test:fixture
bazel build --no//tools/soong:incremental //tools/soong/test:fixture
```

For Android builds, choose an existing directory on a disk with enough
space for a full `OUT_DIR`. The worker defaults to the system temporary
directory, which may be memory-backed. Use the same options on each build
to keep the worker warm.

```sh
bazel build \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //tools/soong/test:fixture
```

Each worker handles requests serially and retains one configuration.
Changing the target, product, release, variant, goals, build identity or
declared tools starts fresh. A failed request discards its state. Each
request refreshes the home directory, temporary directory and tool links.
The worker clears the requested final files before rebuilding and copies
the results into Bazel outputs. Intermediate files stay in the worker's
private directory until reset or shutdown. An abrupt kill can leave an
unused `soong-worker-*` directory. New workers never reuse it.

## Caching and verification

Bazel can reuse complete results locally in either mode. Actions request
network isolation and disable remote execution and remote caching.
Incremental correctness depends on Android's dependency tracking and
timestamps. Changes to undeclared host facilities may require cache
invalidation.

Run `bazel test //tools/soong/...` to exercise the launcher with a
small stand-in driver. The tests check the invocation and compare
warm and clean fixture outputs after a source edit.
A full Android source checkout and host tool set are still needed to build
a [GrapheneBook](../../projects/graphenebook/README.md) image.
