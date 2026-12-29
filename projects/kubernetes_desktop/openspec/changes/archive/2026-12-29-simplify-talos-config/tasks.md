## 1. NoCloud configuration

- [x] 1.1 Test a NoCloud-only boot and the effective desktop rules.
- [x] 1.2 Use the ordinary disk rule and move seed generation into the internal package.
- [x] 1.3 Document the configuration inputs and verify cache reuse, fresh credentials and cleanup.

## Verification

The previous guest failed the NoCloud-only boot check. The standard
disk passed it. The seed test verified both complete udev rules, DHCP,
the instance ID, scheduling, private permissions and fresh tokens.

The disk's Bazel dependencies exclude the guest settings. Two headless
boots used different machine tokens and reached a healthy Talos API.
Changing only the runtime hostname and cluster name applied both changes
without altering the disk checksum. A malformed patch stopped generation
without printing its contents. All guest directories were removed.
