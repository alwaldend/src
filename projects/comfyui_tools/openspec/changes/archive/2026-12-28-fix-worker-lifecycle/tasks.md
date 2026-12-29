## 1. Resolved worker compatibility

- [x] 1.1 Verify that unchanged and unrelated inputs permit reuse and that a changed launch argument blocks it.

## Verification

Retained-run tests accepted catalog whitespace and unrelated node changes, rejected changed launch arguments and selected file changes, and rejected missing fingerprints. The startup fixture passed without a defaults file.
