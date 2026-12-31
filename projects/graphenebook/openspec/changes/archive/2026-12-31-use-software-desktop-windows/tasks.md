## 1. Reproduce the app crashes

- [x] 1.1 Observe the guest after boot completion and identify the affected processes.
- [x] 1.2 Require the first-run window to draw in the desktop boot test.

## 2. Run the first window on the CPU

- [x] 2.1 Gate software drawing on the ARM64 desktop's userdebug boot and preserve executable-memory policy.
- [x] 2.2 Route Launcher icon generation and cache reads through the software path.
- [x] 2.3 Build the Android partitions and verify the first-run window and crash logs in QEMU.
- [x] 2.4 Document the scope and validate the changes.

## Evidence

The previous USB image reached `GRAPHENEBOOK_DESKTOP_READY` and then
failed the new probe in QEMU. Android's crash buffer identified
`com.android.systemui` and a fault in `[anon:swiftshader_jit]`.
The old test ended before the crash. The new test waits for Setup Wizard
to draw and checks the crash buffer during the wait.

With CPU windows and the original kernel, Setup Wizard drew but
SystemUI failed in the wallpaper's `Surface.nativeLockCanvas` call.
With the render node, SystemUI stayed alive and a guest screenshot
showed the GrapheneOS welcome screen. Launcher still crashed in
SwiftShader while generating hardware bitmaps. These observations
come from two QEMU boots of the same userspace.

The combined image passed the ARM64 product and QEMU USB tests. The
userdebug console opened the render node with SELinux enforcing. A
second guest kept the same SystemUI, Launcher and Setup Wizard process
IDs for the last three samples, 35 seconds apart from first to last.
The welcome window had focus, its surface reported `HAS_DRAWN`, and the
1024 by 768 capture showed the first-run UI. No executable-memory denial
or crash from those apps appeared in that run. The test stops before
provisioning. The virtual display does not drive the laptop panel.
