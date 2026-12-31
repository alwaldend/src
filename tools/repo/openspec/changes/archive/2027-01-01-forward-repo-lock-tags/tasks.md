## 1. Propagate manual selection

- [x] 1.1 Reproduce wildcard selection of the generated helpers.
- [x] 1.2 Forward tags through the macro and verify the generated targets.
- [x] 1.3 Exercise explicit lock and test labels.

## Verification

The generated filegroups, update commands and diff tests were selected
by a wildcard build before the fix. With manual tags, both lock families
disappeared from wildcard selection, including the test suites. Explicit
builds produced both update scripts. Both named freshness tests ran and
passed against the pinned manifests.
