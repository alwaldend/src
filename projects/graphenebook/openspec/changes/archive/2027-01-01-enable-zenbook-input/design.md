## Context

The UX3407NA reaches Setup Wizard, but Linux still writes into the same
display. The board describes the keyboard on I²C19 and the touchpad on
I²C0. The booted kernel lacked their bus and HID drivers.

## Goals / Non-Goals

Reserve the firmware display for Android and supply the input drivers
before Android starts. Keep the diagnostic console and QEMU serial shell.
Native display acceleration and changes to Android partitions are out of scope.

## Decisions

Map the desktop console to the virtual framebuffer and retire the EFI
boot console on hardware. Build the GENI controller, GPI DMA and
device-tree HID transport into the desktop kernel. The initramfs has
no module loader for these devices.

## Risks / Trade-offs

The desktop loses visible Linux diagnostics once the console moves.
QEMU can test desktop composition and USB input discovery. Only the laptop
can verify both serial engines, their interrupts and the actual HID devices.
