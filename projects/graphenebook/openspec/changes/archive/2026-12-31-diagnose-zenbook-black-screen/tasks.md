## 1. Diagnose the black screen

- [x] 1.1 Exercise the kernel boot arguments and the full restart sequence against the previous image.
- [x] 1.2 Preserve unused clocks and power domains and suppress automatic panic restarts for the Zenbook.
- [x] 1.3 Request a restart 20 seconds after diagnostics and retain PID 1 on failure.
- [x] 1.4 Build and verify the USB image in QEMU and document the hardware test.

## Verification

The previous kernel failed all three new argument checks. The old USB
image reached the ready marker and timed out without a restart.

The renamed `zenbook_diagnostic_usb` target produced a 67,174,400-byte
disk. Reassembling the same inputs produced identical bytes. The EFI
test recorded both skipped power management passes, the marked board,
Binder, NVMe, the restart notice and the kernel restart in `serial.log`.
A second QEMU boot with the UART disabled displayed the results and
restart notice on the framebuffer. A forced panic without an initramfs
remained halted until the test timeout. The init unit test checked the
20-second delay and a failed restart request with a simulated clock.

The physical UX3407NA displayed the correct board, `Binder: ok`,
`NVMe: nvme0n1`, `GRAPHENEBOOK_READY` and `Restarting in 20s`.
The kernel listed partitions p1 through p16. The recording ended
during the countdown. Both power management flags were tested together.
