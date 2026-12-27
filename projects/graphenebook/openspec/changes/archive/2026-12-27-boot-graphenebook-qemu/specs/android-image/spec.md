## ADDED Requirements

### Requirement: Direct QEMU boot

GrapheneBook SHALL provide a companion GPT and a QEMU launcher for the
x86-64 desktop disk.

#### Scenario: Build persistent settings

- **WHEN** a developer builds `:persistent_disk`
- **THEN** the disk contains uboot_env, vbmeta, frp and bootconfig
- **AND** Android Verified Boot can verify the environment and boot settings with the pinned development key
- **AND** the build is independent of Android compilation

#### Scenario: Start QEMU

- **WHEN** a developer runs `:qemu` with KVM, a Rutabaga-capable QEMU and Lavapipe on Linux x86-64
- **THEN** the pinned firmware boots from the desktop disk with the companion disk at its configured PCI address
- **AND** the launcher provides a serial console and leaves both Bazel outputs unchanged
- **AND** the guest reaches GrapheneOS setup in an SDL window unless running headless
