## 1. Implementation and verification

- [x] 1.1 Record failure cases and implement authenticated atomic schema updates; verify offline command E2E cases.
- [x] 1.2 Generate the real X Go client and verify it compiles and calls a local HTTP fixture.
- [x] 1.3 Verify the uploader still passes its E2E suite after sharing its signer.
- [x] 1.4 Verify partial-success responses retain data and decode Problem variants through their schema discriminator.

## Archive review

Mirrored schema and Go SDK generation remain in the Bazel graph. Six
SDK/uploader verification targets cover request errors and end-to-end use.
