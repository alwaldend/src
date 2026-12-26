## 1. Implementation and verification

- [x] 1.1 Remove the unused tooling and regenerate Bazel metadata.
- [x] 1.2 Validate the module, visibility rules and dependent targets.
- [x] 1.3 Verify the generic Go publisher with an independent disk and local services.

## Archive review

Packer is absent from the build dependencies and tools/yc_image implements the
parameterized Go publisher with explicit disk selection.
