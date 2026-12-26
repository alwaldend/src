## 1. Preserve disk capacity

- [x] 1.1 Cover exact conversion and invalid input with mock plans.
- [x] 1.2 Update the input validation and documentation.
- [x] 1.3 Confirm the ingress VM plan keeps the original disk.

## Verification on 2026-12-26

The 5122 MiB case failed with the original whole GiB validation. The updated
mock tests passed, including rejection of zero and fractional MiB. The
ingress plan excluded disk changes and the live size stayed 5370806272 bytes.
