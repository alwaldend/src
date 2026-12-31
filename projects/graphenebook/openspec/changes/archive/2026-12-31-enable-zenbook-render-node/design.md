## Context

VKMS supplies the virtual display. MiniGBM opens a render node in each
client, then falls back to primary cards when that fails. The allocator
can use the primary card but SystemUI cannot.

## Goals / Non-Goals

Give desktop clients a render node under the existing device policy.
Keep the firmware console intact. The physical display driver and a
replacement for the software renderer are separate work.

## Decisions

Enable the DRM render feature on the pinned VKMS driver. Only the desktop
kernel builds VKMS into the image. Its shared-memory GEM implementation
supports the buffer operations used by MiniGBM. Cuttlefish already labels
the first render node as a GPU device.

Exercise the guest device in the ARM64 USB test and check for denied
primary-card fallbacks. Inspect application lifetimes and crash logs on a
longer run. Android boot completion alone cannot show that the UI is stable.

## Risks / Trade-offs

The render node exposes the driver's render ioctls to GPU clients.
Keep the primary device restricted. SwiftShader can still fail when an
app forbids executable memory. Do not relax those protections.
