## 1. Firmware build

- [x] 1.1 Cover the exact firmware layout and bytes with a regression test.
- [x] 1.2 Pin ASUS and 7-Zip and regenerate the Bazel module declarations.
- [x] 1.3 Extract the selected files and stage the firmware directory.

## 2. Validation

- [x] 2.1 Verify the output against the independently extracted package.
- [x] 2.2 Verify independence from Android and document the target and limitations.

## Verification

The standalone build and test passed on Linux x86-64. All 14 output
files matched the independently extracted ASUS archive byte for byte.
The test rejected the alternate audio DSP payload and a misplaced Wi-Fi
board file. The configured dependency graph contains neither the Android
checkout nor Soong. No hardware boot was attempted.
