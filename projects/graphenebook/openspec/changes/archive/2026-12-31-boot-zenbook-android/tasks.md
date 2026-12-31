## 1. ARM64 userspace

- [x] 1.1 Test and build the locked Android MiniDroid artifacts.
- [x] 1.2 Package a separate EFI USB image with a RAM-only boot path.
- [x] 1.3 Verify Android boot completion and retain the independent diagnostic test.
- [x] 1.4 Document the build, limits and hardware boot procedure.

## Verification

- The Android USB test rejected a diagnostic disk that reached
  `GRAPHENEBOOK_READY` without starting Android init.
- The packaging test covers all four bootconfig alignments. ARM64
  EDK2 loaded a 256 MiB pair of test images from the USB volume and
  the launcher reached the diagnostic init in QEMU.
- A restart with 12 jobs reduced the remaining Ninja graph from
  32,727 actions to 25,229 after 7,499 had completed at eight jobs.
- ARM64 MiniDroid booted in QEMU. The original boot marker appeared
  before `logd` recovered from a failed start. The Cuttlefish serial
  logger also restarted every five seconds without its virtual port.
  The service readiness test rejected that image. The board script
  stops the virtual logger and waits for Android's service properties.
- Both USB tests, the Zenbook kernel test, the diagnostic init tests and
  image builder tests passed. The finished EFI image booted under EDK2
  with a virtual device tree. Android mounted both volumes read-only,
  loaded SELinux policy, activated APEXes and reported
  `GRAPHENEBOOK_ANDROID_READY` at 8.7 seconds of guest uptime.
  Boot on the physical laptop remains unverified.

## Follow-up

The first Bazel interrupt left the Soong worker compiling and the next
request queued. A fresh worker reused the saved Ninja outputs. The Soong
worker owner should check cancellation with a long-running fixture and
verify that the next request can reuse the same worker slot and state.
