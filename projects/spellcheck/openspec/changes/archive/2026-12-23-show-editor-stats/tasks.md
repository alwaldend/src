## 1. Editor

- [x] 1.1 Cover footer content and inference progress.
- [x] 1.2 Implement independently scrolling equal fields.
- [x] 1.3 Verify keyboard layout, updates and model statistics.

## Verification

Android 15 with Gemma 4 E2B showed an eight-word input while the prior
four-word result, its timing and its token counts remained visible beside
the spinner. Completion replaced the text and metrics together. With the
keyboard open the text regions measured 322 and 323 pixels. Dismissing it
expanded both fields. Swiping each field independently in a 175-word draft
left both headings, counts and clipboard actions fixed.
