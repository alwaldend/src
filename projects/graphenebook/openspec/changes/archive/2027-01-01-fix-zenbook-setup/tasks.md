## 1. Reproduce the failure

- [x] 1.1 Observe the activity transitions and distinguish a setup loop from a guest reset.

## 2. Fix and verify the first-run flow

- [x] 2.1 Choose a supported credential flow and preserve the skip and Back choices.
- [x] 2.2 Verify the booted setup flow through the home screen.
- [x] 2.3 Document the result and hardware limitation.

## Verification

The previous image reached Location services twice under ARM64 QEMU.
Both attempts to advance launched BiometricEnrollActivity. Settings
reported no available modality and closed. The Location window regained
focus. The system server and wizard kept the same process IDs. The
emulated guest stayed up. The Zenbook reboot needs a hardware retest.

The desktop reported the secure lock screen feature and neither face
nor fingerprint. Launching the existing screen-lock action directly
showed PIN, Password and Not now. The skip dialog required confirmation.

## 3. Preserve the desktop after provisioning

- [x] 3.1 Reproduce the SystemUI RuntimeShader exception after Start.
- [x] 3.2 Draw content without the hardware ripple on a software canvas and recheck the launcher.

After the picker fix, the emulated desktop reached the launcher and
SystemUI crashed three times in RippleEffectNode.draw. Android rejected
the runtime shader on the software canvas.

The revised ARM64 USB boot test opened the picker after Location,
returned with Back, confirmed skipping the lock, skipped restore and
pressed Start. Both setup flags were set and the launcher retained focus
after 20 seconds without a crash from the setup or desktop processes.
The diagnostic image also passed its separate boot test.

The emulator uses a virtual board and an EFI framebuffer. The physical
reboot after Location still needs a retest on the UX3407NA.
