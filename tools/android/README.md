---
title: Android
description: Android
---

`packages.txt` owns the SDK and NDK package selection used by `:install` and
`:installer_tar`. The latter packages the installer and the pinned Linux x86-64
command-line tools for Ansible deployment without bootstrapping Bazel on the
remote host. It requires a host Java runtime; downloading SDK packages happens
only when the installed command runs, never in a Bazel build action.

## Release manifest versions

Stamped APKs use `STABLE_VERSION` for Android's version name. Build
production APKs on the weekly release branch. Their codes order releases
by ISO week and patch. Development builds use code `1`.

AL's nightly channel appends `.nightly` to the manifest package so the APK
can install alongside the weekly release. Nightly codes use the UTC date
from `STABLE_NIGHTLY_DATE` as a `YYYYMMDD` integer.

The app-owned `launcher.svg` files are rasterized by Bazel at the Android
xxxhdpi size. F-Droid extracts the launcher image from the resulting APK.
