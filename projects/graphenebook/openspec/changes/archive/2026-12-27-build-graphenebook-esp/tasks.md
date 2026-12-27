## 1. Build the partition

- [x] 1.1 Test the partition geometry and the contents of both EFI files.
- [x] 1.2 Build the ESP from the pinned inputs and document the target.
- [x] 1.3 Verify the filesystem and compare independent builds.
- [x] 1.4 Verify that the build and test preserve paths containing spaces.
- [x] 1.5 Pass paths to mtools directly from Go and verify the resulting image.

## Verification

The test rejected an empty FAT16 image and images with either file
replaced. It passed on the Bazel output. A read-only filesystem check
confirmed 32,768 sectors of 512 bytes and two 16-bit allocation tables.
The extracted loader was an x86-64 EFI application.

The default and optimized builds produced identical bytes with the
second build's disk cache disabled. Both used a local checkout whose
manifest and patches matched the lock. Firmware boot was outside scope.

To check output path handling, run
`bazel build --platform_suffix='-ESP output' //projects/graphenebook:esp`.
The action split the image path before the fix. The corrected build
produced the same bytes even with spaces in both Android input names.
The verifier compiled with the standard Go output path and read the
image successfully. A global suffix with spaces breaks the Go standard
library's assembler flags when compiling the test itself.
