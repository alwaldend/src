## 1. Select the profile

- [x] 1.1 Reproduce the missing profile and add the root build option.
- [x] 1.2 Verify explicit selection, clean bootstrap and standalone builds.

## Verification

Bazel rejected the undefined profile before the change. The named build
then selected the Android ARM64 toolchain. With the profile off, the
installer and GrapheneBook packaging built without an SDK or NDK.
Both account profiles built a separate workspace without the Android
repositories.
