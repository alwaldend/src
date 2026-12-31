## Context

The virtual display can present Setup Wizard while Linux owns the
visible console. Firmware already configured the Zenbook panel.

## Goals / Non-Goals

Show Android through the existing display mode and retain software
rendering. Native Snapdragon modesetting, input and persistent storage
are separate work.

## Decisions

Test with a QEMU firmware framebuffer and inspect its contents independently
of Android. Use the simpledrm primary plane for scanout.
Keep the VKMS render device available for importing buffers.

## Risks / Trade-offs

The firmware can select different sizes and channel orders. A QEMU test
cannot verify the Zenbook panel electronics or firmware power state.

## Display selection

The target registers VKMS first and simpledrm second. Select the second
DRM card in the desktop init script. Extend the primary plane's supported
formats to include the RGBA and RGBX buffers used by Android. Reuse the
kernel's existing copy and channel conversion helpers. This avoids
running a separate screen capture service on the guest.
