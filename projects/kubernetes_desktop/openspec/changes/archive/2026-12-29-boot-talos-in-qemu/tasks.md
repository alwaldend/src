## 1. Image and launcher

- [x] 1.1 Cover the expected QEMU boot with a bounded test that retains serial output.
- [x] 1.2 Build a project-local Talos disk and run a disposable guest from that output.

## 2. Verification

- [x] 2.1 Document prerequisites, startup, exit and scope in the project documentation.
- [x] 2.2 Verify the disk, boot, graphics, API health and cleanup.

## Verification

The boot test first failed on the missing project disk target. Building
`//projects/kubernetes_desktop:disk` then produced a 4,453,302,272-byte
raw image after decompression. The headless launcher reached the Talos
v1.14.8 dashboard with maintenance mode ready. Quitting left the compressed
disk checksum unchanged and removed the temporary guest directory.

The Bazel boot test passed with the default firmware and with an explicit
firmware path. Its serial log showed VirtIO GPU initialization, maintenance
mode and a healthy API. The guest used restricted DHCP networking.

Sending SIGHUP to the launcher initially left the expanded disk behind.
After handling terminal disconnects, the same interruption left the
temporary directory empty.
