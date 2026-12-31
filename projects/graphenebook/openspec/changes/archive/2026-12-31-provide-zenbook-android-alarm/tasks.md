## 1. ARM64 alarm support

- [x] 1.1 Reproduce the hardware failure in QEMU without its PL031 RTC.
- [x] 1.2 Provide an isolated MiniDroid software RTC and document its limits.
- [x] 1.3 Verify the USB reaches readiness and the other kernel profiles stay independent.

## Evidence

- The UX3407NA rebooted after Android init failed to create its
  auto-reboot timer. Running the same kernel and ramdisk in QEMU with
  `initcall_blacklist=pl031_driver_init` reproduced the timer error,
  signal 6 and reboot. The normal QEMU RTC had masked this failure.
- The new EFI test rejected the previous disk despite Android's
  readiness message because the guest registered the PL031.
- The generic and both Zenbook kernel tests, both EFI USB tests and
  Buildifier passed. The corrected image registered `rtc-test.1` with
  no PL031. Android reported `GRAPHENEBOOK_ANDROID_READY` at 8.5
  seconds. The same direct-kernel experiment that reproduced the crash
  reached readiness and stayed up through the 28-second observation.
  The software clock provides no hardware wake or persistent wall time.
