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

**Spellchecked** mirrors the draft until proofreading is available. You can
select text in this read-only field or tap its copy icon for the full result.

In apps that support Android text-selection actions, select text and choose
one of the following options from the selection menu.

- **Spellcheck** returns the selected text unchanged as a replacement in
  editable fields. For read-only text, such as a passage on a web page,
  it opens a separate draft you can edit and copy.
- **Open Spellcheck** starts a separate draft in Recents for each selection.
  Editing the draft leaves the original app's text alone.

## Build and test

Build for ARM64 Android 10 or later with
`bazel build //projects/spellcheck/cmd/spellcheck:spellcheck_binary`.
Run `bazel test //projects/spellcheck/...` for build and specification checks.

With `ANDROID_HOME` and `ANDROID_SERIAL` pointing to a test device, run
`bazel run //projects/spellcheck/test:spellcheck_smoke_test` to install
the app and a test caller that verifies both selection actions. On an
emulator with a software keyboard enabled,
set `SPELLCHECK_EXPECT_IME=1` to check keyboard visibility too.
