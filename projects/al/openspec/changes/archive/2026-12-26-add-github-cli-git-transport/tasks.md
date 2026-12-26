## 1. Behavior

- [x] 1.1 Extend isolated behavioral fixtures before implementation; cover helper isolation, unsafe endpoints, shell quoting, transport binding and exact-lease publication.
- [x] 1.2 Implement explicit gh mode and receipt binding; verify the full delivery package suite and representative CLI output.

## 2. Operator guidance and delivery

- [x] 2.1 Update delivery documentation, skill and eval cases; validate skill packaging and offline eval configuration.
- [x] 2.2 Confirm readiness for guarded delivery with strict OpenSpec, repository quality and semantic lint. Exact-commit validation and publication are recorded in the delivery receipt and Git/forge records.

## 3. Review follow-up

- [x] 3.1 Extend the credential/publication fixture to cover a relative forge executable and a bare name on PATH; demonstrate the relative-path failure before fixing it.
- [x] 3.2 Resolve path-containing relative helper executables against the forge directory, preserving bare-name PATH lookup; verify both cases through the credential/publication fixture. Exact-candidate gates and publication are recorded in the delivery receipt.

## Archive review

GH transport publication and endpoint tests bind the selected transport to the
receipt and ignore local routing overrides.
