## 1. Observe the firmware display

- [x] 1.1 Reproduce the console-only output in a QEMU boot with a firmware display.
- [x] 1.2 Require the test to check the firmware screen and preserve a capture.

## 2. Present Android

- [x] 2.1 Route the experimental desktop to the firmware screen and retain graphics protections.
- [x] 2.2 Verify the USB image and the captured first-run screen on the rental.
- [x] 2.3 Document the scope and hardware verification steps.

## Verification

With the original disk, Android reported a drawn Setup Wizard window
at 1024 by 768 while the 800 by 600 firmware screen showed Linux logs.
Selecting simpledrm alone changed the Android display size to 800 by
600, but the hardware composer failed to commit frames. The capture
was black even though the window was drawn.

The display format patch brought the welcome screen to the emulated
firmware display. Two boots produced identical firmware captures with
the GrapheneOS title, language selector, accessibility option and Next
button. The packaged USB image passed the kernel and ARM64 product
checks. SELinux stayed enforcing. With a firmware display, early kernel
messages go to the EFI console. The desktop test now checks the
framebuffer order when serial output starts. The revised checks passed
on the recorded serial log and display output.

The evidence covers first-run output in QEMU. The Zenbook firmware
mode and input devices still need a physical check.
