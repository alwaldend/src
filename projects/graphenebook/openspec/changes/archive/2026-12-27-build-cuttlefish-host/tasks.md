## 1. Build and verify the host package

- [x] 1.1 Add a package test and confirm it fails before the target exists.
- [x] 1.2 Build the host archive and verify the extracted binaries and desktop profile.
- [x] 1.3 Document the build command and verify the published path and source lock.

## Verification

The test initially failed on the missing host target. The eight-job
build used a local checkout whose lock and patches matched the repository.
The archive at the documented Bazel path matched Soong's installed
`cvd-host_package.tar.gz` byte for byte.

The package test found the launcher, assembly and runtime tools, desktop
profile and input mappings. It ran crosvm 0.1.0 and ADB 1.0.41. It also
rejected a broken launcher symlink and a package missing the native
crosvm executable. Host setup and guest boot were outside this test.
