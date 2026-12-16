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

## Bootstrap host commands

`soong_bootstrap` takes Android sources, host tools and a `commands` map
from executable names to Go import paths. It sources the checkout's
`build/soong/scripts/microfactory.bash` and calls `soong_build_go` for
each command. No product configuration is needed. See the
[GrapheneBook bootstrap](../../projects/graphenebook/README.md#build-the-soong-host-commands)
for a complete target.

## Build the Blueprint primary builder

`soong_blueprint` compiles `soong_build` on Linux x86-64. The adapter runs
in the checkout's Go workspace with module downloads disabled. It uses
Soong's source finder and Blueprint configuration to generate
`bootstrap.ninja`. The checkout's Ninja then builds the host binary with
the plugins registered in the supplied build definitions. The graph and
intermediates stay in the private output directory.

This target runs independently of `soong_bootstrap`. The normal
`soong_ui` command would continue into product graph generation.
The existing worker and clean override apply to all three rules.

## Declare a build

The following example assumes the caller supplies a complete Android tree
and any additional host tools needed for the image build. Replace the build identity and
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
    tools = [
        ":image_tools",
        "@soong_host_tools//:bootstrap",
    ],
    variant = "userdebug",
)
```

- Supply one Bazel tree artifact or files preserving their paths under a
  single Android root. Include prebuilts and generated source inputs.
  A recursive glob stops at nested Bazel packages and can omit required files.
- Add `@soong_host_tools//:bootstrap` to `tools` for the GrapheneOS Linux
  shell and Microfactory bootstrap. It supplies `cat`, `chrt`, `date`,
  `dirname`, `mkdir`, `rm`, `sed` and `uname` from `/usr/bin` as Bazel inputs.
  The launcher puts each tool on a private `PATH` by basename. The checkout
  supplies Go. Later build stages can require additional tools.
- Tool versions depend on the host. The scripts also use `/bin/bash`,
  `/bin/pwd`, system libraries and kernel facilities directly.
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
A complete source checkout and additional image tools are still needed to build
a [GrapheneBook](../../projects/graphenebook/README.md) image.
