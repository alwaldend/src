---
title: Spellcheck
description: Android app for on-device proofreading
statuses:
  - active
---

This project starts with an Android launcher built with Jetpack Compose
and Material 3. This skeleton opens a welcome screen. Model installation,
text selection and proofreading are planned separately.

## Build and test

Build for ARM64 Android 10 or later with
`bazel build //projects/spellcheck/cmd/spellcheck:spellcheck_binary`.
Run `bazel test //projects/spellcheck/...` for build and specification checks.

With `ANDROID_HOME` and `ANDROID_SERIAL` pointing to a test device, run
`bazel run //projects/spellcheck/test:spellcheck_smoke_test` to install
the APK and verify the launcher.
