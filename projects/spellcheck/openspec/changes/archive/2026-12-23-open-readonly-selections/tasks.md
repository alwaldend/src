## 1. Read-only text

- [x] 1.1 Reproduce the missing draft with the test caller.
- [x] 1.2 Share the draft launch and document the behavior.
- [x] 1.3 Verify the selection paths on Android.

## Verification

The previous APK failed to open the read-only draft. On Android 15 the
updated caller test verified an exact editable replacement, a new draft and
no replacement for read-only text, a draft for missing editability and
separate Open Spellcheck drafts for both editable and read-only selections.
