## 1. Soong action

- [x] 1.1 Exercise product selection, environment isolation and output handling with a fixture.
- [x] 1.2 Implement the action and reject failed builds and missing outputs.
- [x] 1.3 Document the source and execution platform requirements and validate the targets.

The fixture ran in the Linux sandbox after a source edit. An unchanged build
skipped execution and restoring the original input produced a disk cache hit.
The Go tests cover a missing artifact, a symlink and a failed driver. No
full Android build was run.
