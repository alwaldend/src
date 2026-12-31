## Context

The virtual display can start before Android draws the first app window.
An extended boot shows repeated executable-memory denials and a SystemUI
fault in SwiftShader's JIT code.

## Goals / Non-Goals

Keep userdebug apps on Android's existing software drawing path during
first boot. Keep SELinux enforcing and preserve executable-memory policy.
Hardware acceleration for games, a physical panel driver and provisioning
are separate work.

## Decisions

Gate the fallback with a read-only boot property on the experimental
USB image. Skip renderer preload and use software canvases for ordinary
windows and the wallpaper. Keep the existing display compositor.
Keep VKMS render access for the wallpaper buffer. Quickstep sets the
icon library's bitmap preference before initializing Launcher. This lets
the library use its existing software path without depending on hidden
framework APIs. Check the visible first-run window in the guest after
framework startup.

## Risks / Trade-offs

CPU drawing may be slower. Apps that explicitly request GPU resources
can still fail. A QEMU test cannot establish what appears on the laptop.
