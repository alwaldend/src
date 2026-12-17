---
title: soong
description: Run the Android platform build driver from Bazel
statuses:
  - active
---

`soong_build` runs the source tree's `build/soong/soong_ui.bash` from the
Android root. It passes the same build mode as Android's `m` command.
Soong handles graph generation and execution. The action skips interactive
shell setup, vendor setup hooks and `lunch`. Product builds and graph
generation both select Ninja and the local Go toolchain with Go workspace
and module discovery disabled.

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
The existing worker and clean override apply to all four rules.

## Export a product graph

`soong_graph` accepts the same product and build identity as `soong_build`.
It runs the Android driver with `--no-soong-only` to include Kati,
`--skip-soong-tests` to skip the upstream test suite and `--skip-ninja`
to stop before final execution. Ninja still builds the host tools.

All four rules accept `checkout_lock = "@grapheneos//:checkout.lock"`
in place of `srcs` for a verified [Repo checkout](../repo/README.md).
The launcher resolves the staged lock symlink and reads its sibling
`checkout/` directly. This requires local filesystem access to the
immutable repository. Android handles nested packages and directory
symlinks. In-place edits to a local repository override are invisible
to Bazel unless its lock changes.

Manifest and patch changes invalidate the action. Soong and Ninja track
changes inside the checkout, including the Android compiler. A fresh
checkout can still change timestamps and trigger broad recompilation.

Use `@soong_host_tools//:platform` for the additional host commands.
Set `go_memory_limit` on graph and image targets to pass a soft
`GOMEMLIMIT` to the Go runtime during analysis.

The output directory contains an `out/` snapshot for inspection. Run
Ninja queries from its parent so the combined file can include both Kati
files, the Soong file and its ten shards. Check these names and the shard
count against the release when updating Android. The worker keeps the
original paths in its private files for subsequent builds.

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

Set `--//tools/soong:jobs=8` to run a `soong_build` target with eight
parallel jobs. The default of zero leaves scheduling to the Android driver.
Changing this limit reruns the Bazel action with the same intermediate
directory. Soong's `-j8` and `-j 8` goal arguments also preserve state.

For restartable builds, set `--state-dir` to an existing, trusted local
directory dedicated to this workspace. Give it room for a full `OUT_DIR`
per configuration. Use the same path on future runs.

```sh
bazel build \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //tools/soong/test:fixture
```

The worker reopens a private `soong-v1-*` directory keyed by the action
configuration and the contents of the launcher, host tools and driver
files outside the checkout. A directory lock prevents competing builds from overwriting
live files. If the lock is busy, wait for the other driver to exit.
Intermediates survive failures and restarts. Remove unused state directories
only when the workers and their drivers have stopped. Bazel clean does
not manage this directory.

Without `--state-dir`, the worker keeps one configuration in temporary
storage. It reuses intermediates after an ordinary driver failure and
discards them on shutdown, configuration changes or infrastructure errors.

Both modes refresh the home directory, temporary directory and tool links
and clear requested final files before rebuilding. Only successful driver
invocations can export files to Bazel.

## Caching and verification

Bazel can reuse complete results locally in either mode. Actions request
network isolation and disable remote execution and remote caching.
Incremental correctness depends on Android's dependency tracking and
timestamps. Changes to undeclared host facilities may require cache
invalidation.

Run `bazel test //tools/soong/...` to exercise the launcher with a
small stand-in driver. The tests check the invocation and compare
warm and clean fixture outputs after a source edit.
See [GrapheneBook](../../projects/graphenebook/README.md) for a full image target.
