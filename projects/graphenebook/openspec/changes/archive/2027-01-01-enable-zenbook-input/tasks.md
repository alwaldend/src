## 1. Reproduce the hardware failure

- [x] 1.1 Check the previous USB kernel against the laptop's input and console requirements.

## 2. Build and verify the desktop

- [x] 2.1 Route the desktop console away from the panel and include input drivers.
- [x] 2.2 Verify the kernel, USB boot and visible setup screen on the builder.
- [x] 2.3 Document the physical input checks that remain.

## Verification

The previous USB reached the welcome screen on a UX3407NA. Console
text continued to cover setup and neither built-in input device
responded. The kernel test failed on that image because GENI I²C,
GPI DMA and device-tree HID were missing and the preferred console
was a virtual serial port absent on the board.

The revised kernel passed the configuration and device tree checks.
A separate emulated USB boot with no serial console showed tty0 taking
over and the EFI boot console disabling itself. The diagnostic image
still booted to its ready marker and rebooted. The RAM launcher and
image builder tests passed.

The desktop boot test detected the emulated USB keyboard and mouse
in Android and captured the welcome screen on the firmware display.
Its pixels matched the previous clean QEMU capture. The laptop test
still needs to check sustained console silence, Tab focus, pointer
movement and clicking Next. QEMU has no Glymur I²C devices.
