## 1. Terraform backend shutdown

- [x] Exercise shutdown with an owned lock, a replacement lock, and a legacy lock using the Terraform HTTP endpoints and a local Vault fixture.
- [x] Release only the backend's own lock after draining requests and before releasing credentials.
- [x] Verify the plugin and OpenSpec workspace with Bazel.

## Archive review

TestPluginShutdownReleasesOnlyItsLock covers shutdown draining and
lock-version ownership.
