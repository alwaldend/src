---
title: Android Cuttlefish CLI
description: Pinned Google Cuttlefish client for Linux x86-64
---

`//third_party/com_github_google_android_cuttlefish:cvd` runs the client from
Google's [Cuttlefish base package](https://github.com/google/android-cuttlefish#debian-packages).
Bazel unpacks the Debian archive and its payload without running installation
scripts. The executable keeps the name `cvd` so it dispatches subcommands
correctly.

GrapheneBook also stages `cf_vhost_user_input` and `cvdalloc` from the
same package beside the client for its disposable desktop sessions.
It uses the bundled `mtools` to format and populate its EFI System Partition.
The disk builder uses `simg2img` from the same package to expand Android
sparse images into raw partitions.

`binary_toolchain.json` pins the package and its SHA-256 integrity. For
updates, check the [upstream release](https://github.com/google/android-cuttlefish/releases)
and verify the amd64 package against Google's signed
[Artifact Registry index](https://us-apt.pkg.dev/projects/android-cuttlefish-artifacts/dists/android-cuttlefish/InRelease).
Check that `usr/bin/cvd` still points to `usr/lib/cuttlefish-common/bin/cvd`
and run the [GrapheneBook CLI test](../../projects/graphenebook/README.md#run-the-cuttlefish-cli).
