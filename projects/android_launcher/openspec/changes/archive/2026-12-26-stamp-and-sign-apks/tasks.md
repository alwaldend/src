## 1. App release

- [x] 1.1 Verify development and release manifests and the app signing target.
- [x] 1.2 Build a project-specific launcher icon and verify its extraction from the APK.
- [x] 1.3 Check that the nightly APK registers the existing launcher classes under a separate application ID.

## Archive review

The launcher stamps release versions and nightly IDs with its own signing
role. Its manifest retains the compiled application and activity names.
