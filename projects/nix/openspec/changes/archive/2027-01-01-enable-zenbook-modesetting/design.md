## Context

The ISO embeds the kernel command line in its unified kernel image.
Holding Space during startup did not bring up the boot menu on this laptop.

## Goals / Non-Goals

Allow the existing Qualcomm display driver to take over on a normal boot.
Keep the pinned kernel, device tree and power settings unchanged.

## Decisions

Remove `nomodeset` in the live image and check the embedded command line
in the existing ISO test. This keeps the display experiment to one variable.

## Risks / Trade-offs

The internal panel can still go black if display initialization fails.
Verifying the panel requires booting the physical laptop.
