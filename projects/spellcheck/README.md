---
title: Spellcheck
description: Android app for on-device proofreading
statuses:
  - active
---

Start typing as soon as the app opens, or tap the paste icon at the top
right of the empty field. The field grows from four to ten lines, then
scrolls. Tap the copy icon to copy the entire draft. **Clear**
removes the text. Tap **Undo** to restore it before typing or pasting
anything new. The editor works offline without setup.

## Build and test

Build for ARM64 Android 10 or later with
`bazel build //projects/spellcheck/cmd/spellcheck:spellcheck_binary`.
Run `bazel test //projects/spellcheck/...` for build and specification checks.

With `ANDROID_HOME` and `ANDROID_SERIAL` pointing to a test device, run
`bazel run //projects/spellcheck/test:spellcheck_smoke_test` to install
the APK and verify the editor. On an emulator with a software keyboard enabled,
set `SPELLCHECK_EXPECT_IME=1` to check keyboard visibility too.
