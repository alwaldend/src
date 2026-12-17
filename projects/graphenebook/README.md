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
[Repo rule](../../tools/repo/README.md) checks freshness before
synchronizing and removes Git metadata afterwards. The native child
directory `android/` becomes the root of Bazel's `checkout/` tree.

## Build the Soong host commands

On Linux x86-64, run the following targets explicitly. Both use the full
locked checkout above. Wildcard builds and tests skip them.

```sh
bazel build //projects/graphenebook:bootstrap
bazel test //projects/graphenebook:bootstrap_test
```

The [Soong worker](../../tools/soong/README.md) calls the release's
Microfactory library with its bundled Go compiler. It writes `soong_ui`,
`mk2rbc`, `rbcrun` and `release-config` under
`bazel-bin/projects/graphenebook/bootstrap/`. The smoke test checks the
command interfaces and evaluates a Starlark expression with `rbcrun`.
This stage stops before Blueprint and the Android image build.

When updating the release, check the command map against
`build/soong/soong_ui.bash` and the source paths against
`build/soong/scripts/microfactory.bash`.

## Build the Soong graph generator

```sh
bazel build //projects/graphenebook:soong_build
bazel test //projects/graphenebook:soong_build_test
```

These manual targets use the same locked checkout on Linux x86-64.
Blueprint reads the declared Android build definitions and generates
the bootstrap graph. Ninja builds
`bazel-bin/projects/graphenebook/soong_build/host/linux-x86/bin/soong_build`.
The test starts the executable and checks for core, AIDL, HIDL and XSDC
plugin symbols. This stage does not generate a product graph or image.

The checkout overlay selects Go and Blueprint files across projects.
Nested Bazel packages can hide files from its globs. Check the plugin
inputs and the release's Go workspace when updating the source lock.

## Generate the Android product graph

```sh
bazel build //projects/graphenebook:graph
bazel test //projects/graphenebook:graph_test
```

These manual Linux x86-64 targets use the full locked checkout and the
[Soong platform tools](../../tools/soong/README.md#export-a-product-graph).
The generic `aosp_x86_64-trunk_staging-eng` product lets us inspect the
build before choosing desktop hardware. Soong and Kati generate the graph
without compiling the image.

Start in `bazel-bin/projects/graphenebook/graph/` and inspect
`out/combined-aosp_x86_64.ninja`. The test uses the release's Ninja to
load the exported graph and query the `systemimage` target. Building that
target still requires the source checkout and private build intermediates.

## Build the x86-64 Generic System Image

```sh
bazel build //projects/graphenebook:image
bazel test //projects/graphenebook:image_test
```

The manual image target runs the full Android driver for `systemimage`
and `vbmetaimage` using the same product and locked sources as the graph.
It generates its own build graph, so you can run it directly. Give the
[Soong worker](../../tools/soong/README.md#incremental-development) a
scratch directory with room for the Android build.

Bazel publishes both files under
`bazel-bin/projects/graphenebook/image/target/product/generic_x86_64/`.
The smoke test checks the ext4 signature in `system.img` and the Android
Verified Boot header in `vbmeta.img`. It does not verify signatures or boot
the image.

The pinned generic product disables `vendor.img`. These development
images use Android test keys and require a compatible boot and vendor
environment. A standalone desktop disk image is still pending.
