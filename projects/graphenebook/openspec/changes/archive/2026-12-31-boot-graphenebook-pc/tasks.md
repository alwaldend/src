## 1. Single-disk boot

- [x] 1.1 Reproduce the wake alarm failure and cover PC image and launcher behavior.
- [x] 1.2 Package an ACPI handoff and unchanged GBL on the PC ESP.
- [x] 1.3 Reuse the virtual display and control devices on Q35.

## 2. Validation

- [x] 2.1 Verify completed Android startup and regressions with KVM.
- [x] 2.2 Document the image, launch command and limitations.

## Verification

The original Q35 disk logged a missing ACPI root and rebooted after
`auto_reboot: timer_create failed`. With the same pinned Soong desktop
outputs, the rebuilt disk logged `ACPI: RSDP`, `RTC can wake` and NVMe
discovery by partition UUID. The serial console returned `1` for
`getprop sys.boot_completed` and showed GrapheneOS Setup in focus at
1280×720. The original two-disk guest also reported boot completion. Fastboot
reported `gbl.15656496` and `is-userspace: no`.

Bazel analyzed the production launch graph. Both ESP tests, the three
disk tests, both PC boot slot tests, the serial boot and persistent disk
tests and the two Go tool suites passed. No Android rebuild was required
for the VM checks.
