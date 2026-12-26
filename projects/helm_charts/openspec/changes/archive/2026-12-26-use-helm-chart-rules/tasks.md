## 1. Shared library

- [x] 1.1 Migrate the library and verify the archive and helper render test.
- [x] 1.2 Update the Helm skill and validate its evaluation cases.

## Evidence

The default archive matched `7e6460bd1` byte for byte and the helper render
test passed. Skill validation, discovery and the offline Promptfoo
configuration test passed. A separate read-through of the worker example
selected the package and source macros and kept both Terraform inputs.
