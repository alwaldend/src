## Context

The [UX3407NA project](https://github.com/chrispouliot/linux-zenbook-a14-arm/blob/main/patches/a14-edp-hbr.dtsi)
limits the internal panel to HBR to address link training after suspend.

## Goals / Non-Goals

Test the same limit on cold boot with Linux 7.4. Keep the driver,
SCMI configuration and power settings unchanged.

## Decisions

Set the live image's `hardware.deviceTree.dtbSource` to a copy of the
kernel's board file. Use `fdtput` to change the link frequencies at
`mdss_dp3_out` without rebuilding Linux. The NixOS overlay helper could
not import `libfdt` under ARM64 emulation. The ISO check reads the
resulting link rates from the tree that boots.

## Risks / Trade-offs

The cap reduces available bandwidth. A physical boot is needed to tell
whether it helps with the black screen.
