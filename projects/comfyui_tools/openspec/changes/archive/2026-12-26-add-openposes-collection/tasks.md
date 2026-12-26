## 1. Package the collection

- [x] 1.1 Expose the pinned archive's extracted files through the collection target.
- [x] 1.2 Document how to locate the files and use them in ComfyUI.

## 2. Verify the collection

- [x] 2.1 Build the target, verify that its outputs comprise 46 matching PNG
      and JSON pairs, and inspect a representative pair.

## Archive review

The chrgriffin OpenPoses module pins SHA-256 and exposes 46 PNG/JSON pairs
through its collection target, as recorded in validation (2ae343685).
