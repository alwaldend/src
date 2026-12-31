## 1. Implementation

- [x] 1.1 Select the Android compiler on managed hosts in workspaces that provide the Android configuration.
- [x] 1.2 Test both host configurations, the app build and a workspace without the Android toolchains.

## Verification

Both managed profiles built the launcher APK and ARM64 library locally.
The runner profile used the workstation SDK and NDK paths for the test.
Both also built a standalone project without an NDK repository. The
packaged playbook selected only the two configuration copies with
`--tags bazelrc`.
