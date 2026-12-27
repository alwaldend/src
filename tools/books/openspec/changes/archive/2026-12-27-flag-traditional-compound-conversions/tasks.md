## 1. Contextual spelling checks

- [x] 1.1 Reproduce the missed prompts and protect valid senses.
- [x] 1.2 Extend the scan and compare original and repaired passages.

## Verification

The translation tests passed under Bazel. A scan of 57 pinned originals
reported the six new spelling prompts in four entries. The same check
found none of these prompts in their reviewed replacements.
