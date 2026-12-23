## 1. Selection workflows

- [x] 1.1 Test selection handling and the mirrored result.
- [x] 1.2 Implement quick and open actions, copyable output and launcher artwork.
- [x] 1.3 Verify Android behavior and packaging.

## Verification

The previous APK failed the new result-field check. On Android 15 the
smoke test verified keyboard focus, both action labels, exact replacement
including whitespace, read-only cancellation and both populated fields.
In Settings search, Spellcheck returned to the original text and Open
Spellcheck loaded the selection. Copying the edited result, clearing and
pasting restored both fields. Typing in the result left it unchanged.
Inspected the adaptive icon in the launcher.
