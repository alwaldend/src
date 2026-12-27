## Context

Cuttlefish's QEMU firmware reads instance configuration from the second
virtio disk. The desktop GPT is already complete and reusable.

## Goals / Non-Goals

Build the companion disk without compiling Android. Start the installed
QEMU with the pinned U-Boot firmware and disposable writes. The direct
boot path runs without the Cuttlefish host package or provisioning.

## Decisions

Reuse the GPT writer. Sign the boot environment and bootconfig with
the locked Android development tools and test keys, with deterministic
salts. Use the same PCI slots for the launcher and boot configuration.
Keep QEMU in the development tool and leave the Cuttlefish command intact.

Provide the minimum host replies the boot path needs through private
virtio consoles. The OEM lock reports a locked device and sensor discovery
returns an empty list. Use QEMU's SDL display with the pinned Android
Rutabaga library and the desktop gfxstream decoder. The host library
lacks gfxstream support and the decoder bundled with the QEMU prebuilt
aborts on a Vulkan extension queried by ANGLE. Render with host Lavapipe.

## Risks / Trade-offs

The public test keys offer no production trust. Guest services may need
additional host devices. Record the observed boot stage independently
from verifying the disk layout and signatures.
