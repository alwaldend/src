## 1. Provide the GrapheneBook command

- [x] 1.1 Exercise version and help through a failing CLI test.
- [x] 1.2 Expose the client, document host prerequisites and verify independent execution.

## Verification

The test failed before the client existed and rejected a renamed client.
It then passed with an isolated `/var/tmp`. The Bazel target reported the
pinned version and listed `create` in its help. The configured dependency
graph excluded the Android checkout, host archive and guest images.
Verification left the host unconfigured and started no devices.
