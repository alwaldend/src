## 1. App release

- [x] 1.1 Verify development and release manifests and the app signing target.
- [x] 1.2 Build a project-specific launcher icon and verify its extraction from the APK.
- [x] 1.3 Check that the nightly APK registers the existing activity and service under a separate application ID.

## Archive review

The ingester binary uses the stamped manifest and app-specific Transit key.
Fully qualified activity and service names survive the nightly package suffix.
