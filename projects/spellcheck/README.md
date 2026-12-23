---
title: Spellcheck
description: Android app for on-device proofreading
statuses:
  - active
---

Start typing as soon as the app opens, or tap the paste icon at the top
right of the **Input** row. **Input** and **Spellchecked** share the available
height above the keyboard. Long text scrolls inside each box, with the
word count fixed at the bottom. Tap below the draft to reopen the keyboard
without moving the cursor. Tap the copy icon to copy the entire draft.
Tap the × to clear the draft. Tap the undo arrow to restore it before typing or
pasting anything new. The editor works offline without setup.

With **No model**, **Spellchecked** mirrors the input. Select a model to
proofread locally as you type. You can select text in the read-only result
or copy it in full. An edit cancels the previous check. During a check,
the last result stays visible. A spinner appears beside **Spellchecked**,
or **Checking…** if Android animations are disabled. The result footer
shows the backend (GPU or CPU) and request time, excluding model loading,
plus generated tokens and decoding speed when available.

## How it works

[![Android editor and selection action share a worker that runs LiteRT-LM with a privately cached model](docs/assets/architecture.svg)](docs/assets/architecture.svg)

The editor and the **Spellcheck** action share one background worker. It
sends the prompt and text to LiteRT-LM. The editor displays the correction
and statistics. The selection action returns only the replacement text
to the calling app.

**Open Spellcheck** and read-only selections open a separate draft.
Blank text and text checked with **No model** stay unchanged.

## Settings

In **Settings**, tap **Add model** to open the Android file picker. Choose
a local `.litertlm` file, then tap its row to activate it. Spellcheck saves
the file reference and any prompt override in app preferences. The APK
includes the runtime and a default prompt. The app does not download
the model or send text to a server.

Both entry points try GPU first. If GPU initialization fails, Spellcheck
tries CPU and reuses the loaded engine for subsequent checks.

The first check caches a private copy because LiteRT-LM needs a filesystem
path. Keep the original file in place. Allow space for both the copy and
runtime data. Gemma 4 E2B Instruct used about 3 GiB of extra storage in an
Android 15 emulator. Switching models or choosing **No model** clears the
previous cache. The cross removes a file from the list without deleting
the original.

Edit **Prompt** to change the instructions for both the editor and the
selection shortcut. Edits save automatically. Leave it blank or tap
**Reset to default** to restore the built-in prompt. Ask for just the
replacement text because an editable selection receives the model's reply.

## Selected text

In apps that support Android text-selection actions, select text and choose
one of the following options from the selection menu.

- **Spellcheck** replaces editable selections with the corrected text.
  With **No model** it returns the input unchanged. Canceling a check or
  encountering an error leaves the selection alone. For read-only text it
  opens a separate draft.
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

To test file selection, start with an empty model list and set
`SPELLCHECK_TEST_MODEL` to the name of a sample file visible in the system
picker's Recent view. The test selects it twice and removes the entry.

To exercise inference on a clean test emulator, use the actual Gemma 4 E2B
Instruct file and set `SPELLCHECK_TEST_INFERENCE=1` as well. This test
overrides and resets the prompt. It checks both the draft and the result
received by a separate app.

LiteRT-LM is pinned to 0.19.1 for Android desugaring compatibility. Gemma 4
E2B requests runtime 0.20.0 or later. CPU inference worked on the emulator
with the pinned version.
