## 1. Resume editing

- [x] 1.1 Reproduce cursor displacement and add a keyboard regression test.
- [x] 1.2 Preserve the cursor when tapping unused input space.
- [x] 1.3 Verify keyboard, selection and scrolling behavior on Android.

On Android 15, tapping below a short line inserted Z after the seventh
letter instead of the fifteenth. The same tap now preserves the end
position. Also verified mid-word insertion, replacing selected text and
scrolling a 65-word draft with the keyboard open.
