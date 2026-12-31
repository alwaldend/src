## Context

The laptop shows kernel messages for several seconds after the framebuffer
console takes over. The last visible message gives no evidence about init.

## Goals / Non-Goals

Test late power management and signal completion without relying on the
panel or writing to disk. Native display support is outside this experiment.

## Decisions

Pass `clk_ignore_unused pd_ignore_unused` in the Zenbook command line.
Request one restart from PID 1 after leaving results visible for 20 seconds.
Set `panic=0` so an automatic panic restart cannot mimic the signal.
Use QEMU's exit on guest reset and serial log to verify the whole sequence.

## Risks / Trade-offs

Preserving unused resources can increase power draw. Firmware may boot the
USB again if it is first in the boot order. A failed reset can look like
a hang, so the absence of a restart is inconclusive.
