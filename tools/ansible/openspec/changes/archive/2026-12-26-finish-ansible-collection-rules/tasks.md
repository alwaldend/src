## 1. Collection rules

- [x] 1.1 Cover source and runtime paths in the collection consumer test and reproduce missing content.
- [x] 1.2 Implement and document the collection rules, then build their Stardoc targets.
- [x] 1.3 Verify the resulting runfiles with the Galaxy CLI and packaged playbook syntax tests.

## Verification

The generated rule documentation and both packaging targets built. All 30
packaged playbook syntax tests passed. The collection test verified nested
README paths, renamed role files, plugin and playbook paths and Galaxy
discovery. The runfiles manifest contained no Bazel package metadata under
the collection roots.

Changing each archive's generated BUILD file triggered six fresh downloads
while Galaxy returned HTTP 503. Filtering the mapped files instead keeps the
archive inputs stable and also removes BUILD files from local roles. The
tests used the original checksum-pinned repositories from the Bazel cache.
